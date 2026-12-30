//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p84"
	"unsafe"
)

func Fn1598(m *base.Module) int32 {
	a := m.M
	var aU, b, X, c, R, aV, aW, aX, aY, aZ, Y, S, a0, a1, a2, a3 int32
	var a4, Z, E, a5, aa, a6, a7, a8, a9, ab, F, ba, ac, bb, bc, bd int32
	var be, ad, T, bf, bg, bh, bi, bj, ae, G, bk, bl, bm, bn, bo, bp int32
	var af, n, bq, br, bs, bt, bu, bv, bw, bx, ag, o, by, bz, bA, bB int32
	var bC, bD, bE, bF, ah, f, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ai int32
	var H, bP, bQ, bR, bS, bT, bU, aj, I, bV, bW, bX, bY, bZ, b0, ak int32
	var d, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, al, g, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, am, p, ck, cl, cm, cn, co, cp, cq, cr int32
	var an, q, cs, ct, cu, cv, cw, cx, cy, cz, ao, r, cA, cB, cC, cD int32
	var cE, cF, cG, cH, ap, s, cI, cJ, cK, cL, cM, cN, cO, cP, aq, J int32
	var cQ, cR, cS, cT, cU, cV, ar, t, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var as, u, c4, c5, c6, c7, c8, c9, da, db, at, v, dc, dd, de, df int32
	var dg, dh, di, dj, au, w, dk, dl, dm, dn, do, dp, dq, dr, av, K int32
	var ds, dt, du, dv, dw, dx, aw, h, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, ax, L, dH, dI, dJ, dK, dL, dM, ay, i, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, az, N, dW, dX, dY, dZ, d0, d1, aA, j, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, aB, x, eb, ec, ed, ee, ef, eg, eh int32
	var ei, aC, k, ej, ek, el, em, en, eo, ep, eq, er, aD, y, es, et int32
	var eu, ev, ew, ex, ey, ez, aE, e, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, aF, z, eK, eL, eM, eN, eO, eP, eQ, eR, aG, O, eS, eT int32
	var eU, eV, eW, eX, aH, l, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aI int32
	var P, e7, e8, e9, fa, fb, fc, aJ, A, fd, fe, ff, fg, fh, fi, fj int32
	var fk, aK, B, fl, fm, fn, fo, fp, fq, fr, fs, aL, C, ft, fu, fv int32
	var fw, fx, fy, fz, fA, aM, D, fB, fC, fD, fE, fF, fG, fH, fI, aN int32
	var Q, fJ, fK, fL, fM, fN, fO, aO, aP, aQ, V, aR, W, aS, aT, U int32
	aU = m.G0
	b = aU - 208
	m.G0 = b
	X = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		U = X
		goto b
	}
	R = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	aY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	Y = Fn1616(m, b+172, b+176, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5]))) = Y
	if Y == 0 {
		goto a
	}
	S = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	Z = Fn1616(m, b+168, b+176, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7]))) = Z
	if Z == 0 {
		goto a
	}
	E = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	aa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	ab = Fn1616(m, b+164, b+176, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12]))) = ab
	if ab == 0 {
		goto a
	}
	F = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	ac = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	ad = Fn1616(m, b+160, b+176, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17]))) = ad
	if ad == 0 {
		goto a
	}
	T = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	bi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	bj = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	ae = Fn1616(m, b+156, b+176, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[21]))) = ae
	if ae == 0 {
		goto a
	}
	G = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	bo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	af = Fn1616(m, b+152, b+176, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[25]))) = af
	if af == 0 {
		goto a
	}
	n = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	ag = Fn1616(m, b+148, b+176, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33]))) = ag
	if ag == 0 {
		goto a
	}
	o = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	ah = Fn1616(m, b+144, b+176, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38]))) = ah
	if ah == 0 {
		goto a
	}
	f = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	ai = Fn1616(m, b+140, b+176, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))) = ai
	if ai == 0 {
		goto a
	}
	H = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[46])))
	aj = Fn1616(m, b+136, b+176, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[47]))) = aj
	if aj == 0 {
		goto a
	}
	I = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	ak = Fn1616(m, b+132, b+176, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[51]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	al = Fn1616(m, b+128, b+176, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = al
	if al == 0 {
		goto a
	}
	g = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	am = Fn1616(m, b+124, b+176, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	cq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	cr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	an = Fn1616(m, b+120, b+176, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65]))) = an
	if an == 0 {
		goto a
	}
	q = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	ao = Fn1616(m, b+116, b+176, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	ap = Fn1616(m, b+112, b+176, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	aq = Fn1616(m, b+108, b+176, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74]))) = aq
	if aq == 0 {
		goto a
	}
	J = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	cU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49])))
	cV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76])))
	ar = Fn1616(m, b+104, b+176, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77]))) = ar
	if ar == 0 {
		goto a
	}
	t = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63])))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[64])))
	as = Fn1616(m, b+100, b+176, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	at = Fn1616(m, b+96, b+176, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81]))) = at
	if at == 0 {
		goto a
	}
	v = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = de
	df = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	au = Fn1616(m, b+92, b+176, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83]))) = au
	if au == 0 {
		goto a
	}
	w = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	av = Fn1616(m, b+88, b+176, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85]))) = av
	if av == 0 {
		goto a
	}
	K = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	aw = Fn1616(m, b+84, b+176, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[88]))) = aw
	if aw == 0 {
		goto a
	}
	h = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	ax = Fn1616(m, b+80, b+176, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))) = ax
	if ax == 0 {
		goto a
	}
	L = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	dL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[93])))
	ay = Fn1616(m, b+76, b+176, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94]))) = ay
	if ay == 0 {
		goto a
	}
	i = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	az = Fn1616(m, b+72, b+176, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	aA = Fn1616(m, b+68, b+176, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99]))) = aA
	if aA == 0 {
		goto a
	}
	j = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	aB = Fn1616(m, b+64, b+176, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102]))) = aB
	if aB == 0 {
		goto a
	}
	x = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	eh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	ei = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	aC = Fn1616(m, b+60, b+176, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105]))) = aC
	if aC == 0 {
		goto a
	}
	k = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = el
	em = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	er = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	aD = Fn1616(m, b+56, b+176, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))) = aD
	if aD == 0 {
		goto a
	}
	y = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	ey = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	ez = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	aE = Fn1616(m, b+52, b+176, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111]))) = aE
	if aE == 0 {
		goto a
	}
	e = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	aF = Fn1616(m, b+48, b+176, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = aF
	if aF == 0 {
		goto a
	}
	z = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	eR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	aG = Fn1616(m, b+44, b+176, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117]))) = aG
	if aG == 0 {
		goto a
	}
	O = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	eW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[49])))
	eX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[119])))
	aH = Fn1616(m, b+40, b+176, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120]))) = aH
	if aH == 0 {
		goto a
	}
	l = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	aI = Fn1616(m, b+36, b+176, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))) = aI
	if aI == 0 {
		goto a
	}
	P = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	fb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	fc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	aJ = Fn1616(m, b+32, b+176, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[125]))) = aJ
	if aJ == 0 {
		goto a
	}
	A = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	fj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[127])))
	fk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	aK = Fn1616(m, b+28, b+176, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[128]))) = aK
	if aK == 0 {
		goto a
	}
	B = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	fs = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67])))
	aL = Fn1616(m, b+24, b+176, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[130]))) = aL
	if aL == 0 {
		goto a
	}
	C = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	aM = Fn1616(m, b+20, b+176, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132]))) = aM
	if aM == 0 {
		goto a
	}
	D = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	fH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[127])))
	fI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	aN = Fn1616(m, b+16, b+176, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	fN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	fO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	aO = Fn1616(m, b+12, b+176, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[137]))) = aO
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		U = 0
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	V = 0
	if aQ == V {
		aT = V
		goto c
	}
	U = V
b:
	m.G0 = b + 208
	return U
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = aT
	goto b
a:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		U = X
		goto b
	}
	W = -1
	aS = aR + W
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		U = W
		goto b
	}
	aT = W
	goto c
}
func Fn3392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dW, b, bz, dX, aU, aV, bA, aW, bB, aX, dY, dZ, bC, d0, as, bD int32
	var aY, d1, at, d2, d3, d4, au, bE, bF, av, bG, aZ, a0, bH, d5, aw int32
	var bI, e, ax, d6, d7, bJ, d8, bK, d9, T, ea, bL, bM, bN, eb, ec int32
	var ed, ay, bO, bP, bQ, ee, h, ef, a1, eg, bR, eh, ei, ej, ek, t int32
	var az, bS, a2, bT, el, em, X, a3, bU, a4, u, en, a5, v, eo, bV int32
	var a6, bW, a7, bX, ep, w, x, aA, bY, Y, bZ, aB, b0, b1, b2, b3 int32
	var b4, b5, eq, er, es, aC, b6, b7, b8, U, et, a8, y, eu, b9, a9 int32
	var ca, ba, cb, ev, z, A, B, ew, cc, bb, ex, cd, ey, ez, c, eA int32
	var eB, eC, aD, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, C, eD, bc int32
	var D, eE, co, bd, cp, be, cq, eF, E, i, j, cr, eG, eH, Z, aa int32
	var cs, ct, bf, bg, cu, cv, aE, F, aF, r, cw, d, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, eI, eJ, cH, ab, eK, G, s, eL, cI, eM int32
	var eN, eO, eP, eQ, bh, cJ, bi, cK, eR, cL, bj, cM, eS, eT, bk, eU int32
	var aG, cN, aH, cO, cP, cQ, cR, aI, cS, cT, cU, cV, ac, cW, cX, cY int32
	var V, eV, eW, cZ, eX, c0, eY, eZ, k, e0, bl, e1, c1, e2, e3, e4 int32
	var e5, H, aJ, c2, bm, c3, e6, e7, ad, c4, c5, c6, c7, e8, l, e9 int32
	var fa, bn, fb, c8, n, fc, fd, fe, ff, fg, aK, c9, da, fh, ae, bo int32
	var db, bp, dc, dd, de, df, af, dg, bq, br, bs, fi, fj, bt, dh, fk int32
	var fl, ag, di, dj, ah, dk, dl, dm, dn, do, dp, dq, ai, aj, ak, dr int32
	var ds, aL, dt, du, dv, dw, dx, dy, I, J, K, L, dz, bu, bv, al int32
	var am, an, dA, dB, dC, fm, fn, ao, dD, aM, dE, dF, fo, bw, dG, fp int32
	var fq, aN, aO, fr, fs, ap, dH, dI, dJ, dK, aP, aQ, aR, bx, dL, dM int32
	var o, p, q, dN, by, N, O, P, dO, dP, Q, R, S, dQ, dR, f int32
	var g, aS, dS, dT, aT, dU, dV, aq, ar int32
	var ft int64
	var W float64
	_, _, _ = d4, ea, ed
	dW = m.G0
	b = dW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bz = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	ft = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ft
	if l3 == 0 {
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto q
	}
	if aU == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 7633
	ea = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	bL = T + 6745
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if l2 < 1 {
		goto al
	}
	bM = 2
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	if l2 < 1 {
		goto an
	}
	bN = T + 27635
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, T+124861, b)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	bQ = m.G1
	Fn3199(m, bQ+7624, 193, bQ+2677)
	a = m.M
	aq = b
	ar = 0
j:
	m.G0 = aq + 80
	return ar
a:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if aS == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dS {
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dT
	if dT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if aT == 0 {
		aq = f
		ar = g
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		aq = f
		ar = g
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dV
	if dV != 0 {
		aq = f
		ar = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aq = f
	ar = g
	goto j
k:
	if Q == 0 {
		f = R
		g = S
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dQ {
		f = R
		g = S
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR
	if dR != 0 {
		f = R
		g = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = R
	g = S
	goto a
e:
	dO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dO {
		Q = O
		R = b
		S = P
		goto k
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dP
	if dP != 0 {
		Q = O
		R = b
		S = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	Q = O
	R = b
	S = P
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(by))) = dN + 1
	N = c
	O = d
	P = by
	goto e
b:
	if o == 0 {
		Q = p
		R = b
		S = q
		goto k
	}
	N = o
	O = p
	P = q
	goto e
P:
	bx = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		o = aP
		p = aQ
		q = bx
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		o = aP
		p = aQ
		q = bx
		goto b
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	o = aP
	p = aQ
	q = bx
	goto b
f:
	fo = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[140])))
	dG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dG {
		aN = bw
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dG + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[140])))
	aN = fq
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	fr = m.G9
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ap = Fn3226(m, fs, b+60, -2147483647, aO)
	a = m.M
	if ap == aO {
		goto t
	}
	dH = 0
	Fn3234(m, ap, dH, dH)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	dK = m.G1
	Fn3199(m, dK+7624, 229, dK+2677)
	a = m.M
	if aN == 0 {
		N = c
		O = d
		P = aO
		goto e
	}
	aP = c
	aQ = d
	aR = aN
	goto P
c:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if dF < 1073741824 {
		dN = dF
		by = d
		goto O
	}
	N = c
	O = d
	P = d
	goto e
Q:
	if dE != 0 {
		goto f
	}
	goto c
l:
	dE = int32(uint32(aM) >> 31)
	goto Q
u:
	if ao == 0 {
		goto c
	}
	if ae&2 != 0 {
		goto aq
	}
	dD = ao
ar:
	aM = dD
	goto l
as:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = fm - fn
	goto u
R:
	o = dB
	p = dC
	q = 0
	goto b
g:
	dA = m.G1
	Fn3199(m, dA+7624, an, dA+2677)
	a = m.M
	dB = al
	dC = am
	goto R
v:
	al = 0
	am = bu
	an = bv
	goto g
at:
	Fn3198(m, u, x, aA, w)
	a = m.M
	bu = 0
	bv = 208
	goto v
d:
	dz = m.G1
	Fn3199(m, dz+7624, K, dz+2677)
	a = m.M
	aP = I
	aQ = J
	aR = L
	goto P
S:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	I = dy
	J = du
	K = dw
	L = dx
	goto d
au:
	ds = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ds
	aL = 0
	dt = 205
	if ds != 0 {
		I = aL
		J = aL
		K = dt
		L = t
		goto d
	}
	du = aL
	dv = X
	dw = dt
	dx = t
	dy = aL
	goto S
h:
	dr = m.G1
	Fn3199(m, dr+7624, ak, dr+2677)
	a = m.M
	dB = ai
	dC = aj
	goto R
T:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	ai = dq
	aj = dn
	ak = dp
	goto h
av:
	if aJ <= 1073741823 {
		goto aw
	}
	ai = c
	aj = d
	ak = 224
	goto h
ax:
	if az <= 1073741823 {
		goto ay
	}
	di = 0
	ai = di
	aj = di
	ak = 203
	goto h
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(u)+92))
	a5 = en
aA:
	v = *(*int32)(unsafe.Add(a, uint32(a5)))
	if v == 0 {
		goto aB
	}
	eo = m.G5
	if v != eo {
		goto aC
	}
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if bV != 0 {
		a5 = bV
		goto aA
	}
	a6 = 0
	w = a6
	x = a6
	aA = a6
aD:
	bY = m.Env.PyObject_Size(m, a4)
	a = m.M
	if bY == -1 {
		goto U
	}
	Y = m.Env.PyLong_FromSsize_t(m, bY)
	a = m.M
	if Y == 0 {
		goto U
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aA
	if aB == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if w != 0 {
		goto aE
	}
	f = b
	g = Y
	goto a
V:
	if h != 0 {
		goto aF
	}
	bu = 0
	bv = 204
	goto v
aG:
	ee = m.Env.PyObject_GetAttr(m, ax, bJ)
	a = m.M
	h = ee
	goto V
m:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if d6&1 != 0 {
		goto az
	}
	d7 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[141])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bK == 0 {
		goto aG
	}
	d9 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ax, bJ)
	a = m.M
	h = d9
	goto V
L:
	switch l2 + -1 {
	case 0:
		aZ = 0
		goto W
	case 1:
		goto aH
	default:
		goto ai
	}
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto i
M:
	aX = 0
	dY = m.G1
	dZ = Fn3314(m, l3, l1+l2<<2, b+56, aX, b+72, l2, aU, dY+7633, aX)
	a = m.M
	if dZ < aX {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bC != 0 {
		aY = bC
		goto aI
	}
	d0 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[142])))
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bD {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bD + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	aY = as
aI:
	if l2 != 0 {
		e = aY
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d1 != 0 {
		e = aY
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 7633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 125320
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, at+124861, b+32)
	a = m.M
	goto q
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	goto M
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	goto N
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	if aZ != 0 {
		e = aZ
		goto m
	}
	d5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[142])))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	e = aw
	goto m
aH:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bG + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aZ = av
	goto W
aj:
	bL = T + 7219
	goto ak
al:
	bM = 1
	goto am
an:
	bN = T + 125320
	goto ao
aF:
	ef = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[143])))
	eg = m.G5
	if a1 == eg {
		goto aP
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	ei = m.G27
	if bR == ei {
		goto X
	}
	if eh&268435456 == 0 {
		goto X
	}
aP:
	ej = m.Env.PyNumber_Remainder(m, a1, h)
	a = m.M
	t = ej
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto ax
	}
	if 1073741823 < az {
		goto Y
	}
	bS = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	bT = 205
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	X = Fn3226(m, em, b+60, -2147483647, a2)
	a = m.M
	if X != 0 {
		goto aR
	}
	I = 0
	J = a2
	K = bT
	L = t
	goto d
X:
	ek = m.Env.PyUnicode_Format(m, a1, h)
	a = m.M
	t = ek
	goto aQ
aR:
	a3 = 0
	Fn3234(m, X, a3, a3)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if bU <= 1073741823 {
		goto au
	}
	I = 0
	J = a3
	K = bT
	L = t
	goto d
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bW + 1
aS:
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
aT:
	ep = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = ep
	x = a7
	aA = v
	goto aD
U:
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn3197(m, u, er)
	a = m.M
	if es == 0 {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)+88))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b6
	if aC == b6 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	Fn3198(m, u, x, aA, w)
	a = m.M
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(U)+92))
	a8 = et
aU:
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if y == 0 {
		goto aV
	}
	eu = m.G5
	if y != eu {
		goto aW
	}
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if b9 != 0 {
		a8 = b9
		goto aU
	}
	a9 = 0
	z = a9
	A = a9
	B = a9
aX:
	ew = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[144])))
	bb = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cd == 0 {
		goto aY
	}
	ey = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, bb, cc)
	a = m.M
	c = ey
aZ:
	if c != 0 {
		goto a0
	}
	eA = m.G4
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn3197(m, U, eB)
	a = m.M
	if eC == 0 {
		goto a1
	}
	aD = *(*int32)(unsafe.Add(a, uint32(U)+88))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = ce
	if aD == ce {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ch + 1
a2:
	Fn3198(m, U, z, A, B)
	a = m.M
	f = b
	g = e
	goto a
aE:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(b4 <= 1073741823) {
		f = b
		g = Y
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		f = b
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = b
	g = Y
	goto a
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a3:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cb + 1
a4:
	ev = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = ba
	A = y
	B = ev
	goto aX
aY:
	ez = m.Env.PyObject_GetAttr(m, bb, cc)
	a = m.M
	c = ez
	goto aZ
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
a5:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = m.G12
	if eG == eH {
		goto a6
	}
	aE = -2147483647
	F = c
	aF = b + 60
	r = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	cw = 0
	d = Fn3226(m, F, aF, aE, cw)
	a = m.M
	if r == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if d == 0 {
		goto a7
	}
	if i == 0 {
		goto C
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if E == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[145])))
	if d != eJ {
		goto a8
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cH {
		N = c
		O = d
		P = e
		goto e
	}
	dN = cH
	by = e
	goto O
a9:
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cp + 1
ba:
	be = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cq + 1
bb:
	eF = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	E = D
	i = be
	j = eF
	goto Z
a1:
	Fn3198(m, U, z, A, B)
	a = m.M
	bu = 0
	bv = 213
	goto v
a0:
	if z == 0 {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ci {
		goto F
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cj
	if cj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if A == 0 {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto G
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if B == 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto H
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bc = eD
bc:
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	if D == 0 {
		goto bd
	}
	eE = m.G5
	if D != eE {
		goto a9
	}
bd:
	co = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if co != 0 {
		bc = co
		goto bc
	}
	bd = 0
	E = bd
	i = bd
	j = bd
	goto Z
a6:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs + 1
be:
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct + 1
bf:
	bf = 2
	bg = b + 56
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		aE = bf
		F = Z
		aF = bg
		r = aa
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		aE = bf
		F = Z
		aF = bg
		r = aa
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bf
	F = Z
	aF = bg
	r = aa
	goto A
a8:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if eV&1 != 0 {
		goto bg
	}
	eW = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[141])))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if c0 == 0 {
		goto bh
	}
	eY = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, V, cZ)
	a = m.M
	k = eY
bi:
	if k != 0 {
		goto bj
	}
	al = c
	am = d
	an = 225
	goto g
a7:
	ab = *(*int32)(unsafe.Add(a, uint32(C)+88))
	eK = m.G15
	if ab == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eK)))
	if G != s {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = 0
	aH = ab
bl:
	cO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cO {
		goto I
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ + 1
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = E
	if aI == 0 {
		goto J
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cT
	if cT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto K
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	ac = 0
	if j == ac {
		o = c
		p = ac
		q = e
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		o = c
		p = ac
		q = e
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		o = c
		p = ac
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = c
	p = ac
	q = e
	goto b
n:
	if d != 0 {
		goto bn
	}
	cY = 218
bo:
	Fn3198(m, C, i, E, j)
	a = m.M
	al = c
	am = 0
	an = cY
	goto g
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if cI&67108864 == 0 {
		goto bp
	}
	eM = Fn3207(m, G, s)
	a = m.M
	bk = eM
ab:
	if bk == 0 {
		goto n
	}
	eU = *(*int32)(unsafe.Add(a, uint32(C)+88))
	aG = eU
ac:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = cN
	if aG == cN {
		goto I
	}
	aH = aG
	goto bl
bp:
	eN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+84))
	if -1 < eO {
		goto o
	}
	if -1 < cI {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if eP&1073741824 == 0 {
		goto o
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eQ&64 == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if bh == 0 {
		goto bq
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if cJ < 1 {
		goto n
	}
	bi = bh + 16
	cK = cJ
br:
	eR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if eR == s {
		aG = ab
		goto ac
	}
	cL = cK + -1
	if cL == 0 {
		goto n
	}
	bi = bi + 4
	cK = cL
	goto br
o:
	eT = m.Env.PyErr_GivenExceptionMatches(m, G, s)
	a = m.M
	bk = eT
	goto ab
bq:
	bj = G
bs:
	if bj == 0 {
		goto bt
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cM != s {
		bj = cM
		goto bs
	}
	aG = ab
	goto ac
bt:
	eS = m.G24
	bk = base.B2i32(s == eS)
	goto ab
bn:
	cY = 208
	goto bo
bg:
	e8 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[142])))
	e9 = m.G5
	if l == e9 {
		goto ad
	}
	if d == l {
		goto c
	}
	fa = m.G10
	if V != fa {
		goto bu
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(bn) {
		goto bv
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if base.F64_lt(W, base.F64_convert_i32_s(fb*(1-bn&3))) == 0 {
		goto c
	}
	goto f
bh:
	eZ = m.Env.PyObject_GetAttr(m, V, cZ)
	a = m.M
	k = eZ
	goto bi
bj:
	e0 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[146])))
	e1 = m.G5
	if bl == e1 {
		goto bw
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	e3 = m.G27
	if c1 == e3 {
		goto ae
	}
	if e2&268435456 == 0 {
		goto ae
	}
bw:
	e4 = m.Env.PyNumber_Remainder(m, bl, k)
	a = m.M
	H = e4
bx:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if H == 0 {
		goto av
	}
	if 1073741823 < aJ {
		goto af
	}
	c2 = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	c3 = 226
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	ad = Fn3226(m, e7, b+60, -2147483647, bm)
	a = m.M
	if ad == bm {
		I = c
		J = d
		K = c3
		L = H
		goto d
	}
	c4 = 0
	Fn3234(m, ad, c4, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		I = c
		J = d
		K = c3
		L = H
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6
	c7 = 226
	if c6 == 0 {
		du = d
		dv = ad
		dw = c7
		dx = H
		dy = c
		goto S
	}
	I = c
	J = d
	K = c7
	L = H
	goto d
ae:
	e5 = m.Env.PyUnicode_Format(m, bl, k)
	a = m.M
	H = e5
	goto bx
p:
	if 0 <= ag {
		dE = ag
		goto Q
	}
	al = c
	am = d
	an = 227
	goto g
ad:
	fk = m.Env.PyObject_RichCompare(m, d, l, int32(0))
	a = m.M
	fl = Fn3382(m, fk)
	a = m.M
	ag = fl
	goto p
bu:
	fh = m.G26
	if V != fh {
		goto ad
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ae != bo {
		goto by
	}
	af = int32(uint32(ae) >> 3)
bz:
	if af == 0 {
		goto c
	}
	if af == 1 {
		goto as
	}
	dg = af<<2 + 8
	bq = af
	br = d + dg
	bs = l + dg
bA:
	fi = *(*int32)(unsafe.Add(a, uint32(br)))
	fj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = fi - fj
	if uint32(bq) < 2 {
		ao = bt
		goto u
	}
	dh = -4
	if bt == 0 {
		bq = bq + -1
		br = br + dh
		bs = bs + dh
		goto bA
	}
	ao = bt
	goto u
bv:
	if uint64(base.I64_reinterpret_f64(W)<<1) < 18437736874454810624 {
		goto bB
	}
	if base.F64_lt(W, float64(0)) != 0 {
		goto f
	}
	goto c
bB:
	c8 = bn & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto bC
	}
	if 1 < uint32(c8) {
		goto c
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		goto f
	}
bD:
	n = m.Env.PyObject_RichCompare(m, d, l, int32(0))
	a = m.M
	if n != 0 {
		goto bE
	}
	al = c
	am = d
	an = 227
	goto g
bC:
	if c8 == 0 {
		goto f
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto bD
bE:
	fc = m.G18
	if n == fc {
		goto ag
	}
	fd = m.G17
	if n == fd {
		goto ag
	}
	fe = m.G5
	if n != fe {
		goto bF
	}
ag:
	ff = m.G18
	aK = base.B2i32(n == ff)
bG:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		ag = aK
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	if da != 0 {
		ag = aK
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ag = aK
	goto p
bF:
	fg = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aK = fg
	goto bG
by:
	db = 3
	bp = ae & db
	dc = bo & db
	if !(uint32(bp) <= uint32(dc)) {
		aM = -1
		goto l
	}
	if !(uint32(dc) <= uint32(bp)) {
		aM = 1
		goto l
	}
	dd = 3
	de = int32(uint32(ae) >> (uint(dd) % 32))
	df = (de - int32(uint32(bo)>>(uint(dd)%32))) * (1 - bp)
	if df != 0 {
		aM = df
		goto l
	}
	af = de
	goto bz
ay:
	dj = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	ah = 0
	dk = 203
	if dj == ah {
		dn = ah
		do = h
		dp = dk
		dq = ah
		goto T
	}
	ai = ah
	aj = ah
	ak = dk
	goto h
aw:
	dl = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	dm = 224
	if dl != 0 {
		ai = c
		aj = d
		ak = dm
		goto h
	}
	dn = d
	do = k
	dp = dm
	dq = c
	goto T
aq:
	dD = 0 - ao
	goto ar
}
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, a0, dS, aq, ar, a1, as, dT, dU, a2, dV, a3, dW, a4, at int32
	var dX, W, dY, dZ, d0, X, a5, a6, au, a7, d1, a8, d2, a9, q, d3 int32
	var ba, d, d4, bb, d5, Y, d6, d7, d8, Z, bc, bd, be, d9, l, ea int32
	var eb, ec, ed, bf, bg, bh, bi, r, ee, av, v, ef, bj, aw, bk, ax int32
	var bl, eg, aa, g, h, eh, bm, ei, bn, ej, ek, e, bo, el, w, bp int32
	var em, en, J, bq, br, bs, bt, bu, bv, bw, ab, bx, by, bz, bA, bB int32
	var bC, bD, ay, bE, bF, bG, K, eo, x, s, ep, bH, eq, er, es, et int32
	var eu, az, bI, bJ, aA, ev, bK, aB, bL, ew, ex, aC, ey, ac, bM, ad int32
	var bN, bO, ez, bP, eA, bQ, ae, bR, bS, bT, bU, eB, bV, eC, bW, eD int32
	var bX, af, bY, bZ, b0, b1, b2, b3, b4, b5, eE, eF, eG, eH, b6, b7 int32
	var eI, ag, eJ, b8, eK, eL, t, b9, eM, aD, eN, L, ca, cb, eO, eP int32
	var eQ, cc, eR, cd, eS, eT, y, ce, eU, aE, eV, N, cf, cg, eW, eX int32
	var eY, ch, F, ci, cj, ck, cl, cm, cn, co, G, cp, cq, cr, cs, ct int32
	var cu, cv, H, eZ, aF, z, e0, cw, aG, cx, aH, cy, e1, A, i, j int32
	var aI, cz, aJ, e2, B, cA, e3, e4, C, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, e5, aK, e6, O, cM, cN, cO, e7, f, e8, D, e9 int32
	var n, fa, fb, fc, P, aL, aM, cP, cQ, aN, aO, cR, aP, fd, aQ, cS int32
	var fe, cT, aR, cU, aS, aT, cV, cW, aU, cX, ff, k, ah, fg, fh, cY int32
	var ai, cZ, c0, c1, fi, c2, fj, c3, aj, c4, c5, c6, c7, fk, c8, fl int32
	var c9, fm, da, ak, db, dc, dd, de, df, dg, dh, di, dj, fn, fo, fp int32
	var dk, p, fq, dl, fr, dm, fs, ft, I, fu, fv, Q, R, dn, do, aV int32
	var aW, dp, dq, al, u, E, am, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, an, aX, dB, dC, dD, aY, S, T, dE, dF, dG, dH, o, dI, dJ int32
	var fw, aZ, U, dK, dL, dM, c, ao, dN, dO, ap, dP, dQ, V int32
	var fx int64
	_, _ = d0, d8
	dR = m.G0
	b = dR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	fx = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fx
	if l3 == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 65512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 125320
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, Y+124861, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	be = m.G1
	Fn3457(m, be+65477, 691, be+4472)
	a = m.M
	V = 0
f:
	m.G0 = b + 80
	return V
M:
	if l != 0 {
		goto aq
	}
	o = 693
c:
	dI = m.G1
	Fn3457(m, dI+65477, o, dI+4472)
	a = m.M
	c = 0
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto l
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		V = c
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		V = c
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	if dQ != 0 {
		V = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	V = c
	goto f
ar:
	d9 = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	l = d9
	goto M
m:
	d3 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[149])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bb == 0 {
		goto ar
	}
	d5 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	l = d5
	goto M
K:
	if l2 != 1 {
		goto ap
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a7 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	d1 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < a8 {
		goto at
	}
	d2 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d2))) = a8 + 1
at:
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	q = a9
	goto m
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
L:
	as = 0
	dT = m.G1
	dU = Fn3584(m, l3, l1+l2<<2, b+56, as, b+72, l2, aq, dT+65512, as)
	a = m.M
	if dU < as {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a2 != 0 {
		at = a2
		goto au
	}
	dV = m.G18
	a3 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < a3 {
		goto av
	}
	dW = m.G18
	*(*int32)(unsafe.Add(a, uint32(dW))) = a3 + 1
av:
	a4 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	at = a4
au:
	if l2 != 0 {
		q = at
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX != 0 {
		q = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 65512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 125320
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, W+124861, b+32)
	a = m.M
	goto j
ao:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	goto L
n:
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		goto N
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	dM = m.G1
	Fn3457(m, dM+65477, aZ, dM+4472)
	a = m.M
	c = 0
	goto a
O:
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	fw = m.G17
	c = fw
	goto a
aq:
	ea = m.G18
	if l == ea {
		goto P
	}
	eb = m.G17
	if l == eb {
		goto P
	}
	ec = m.G5
	if l != ec {
		goto ax
	}
P:
	ed = m.G18
	bg = base.B2i32(l == ed)
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bg == 0 {
		goto az
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(r)+92))
	av = ee
aA:
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	if v == 0 {
		goto aB
	}
	ef = m.G5
	if v != ef {
		goto aC
	}
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bj != 0 {
		av = bj
		goto aA
	}
	aw = 0
	aa = aw
	g = aw
	h = aw
aD:
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[149])))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bn == 0 {
		goto aE
	}
	ej = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, d, bm)
	a = m.M
	e = ej
aF:
	if e == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	el = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[150])))
	if w == 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bp + 1
aI:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[151])))
	J = m.Env.PyObject_VectorcallMethod(m, en, b+56, int32(-2147483647), w)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto R
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if J == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aa
	if ab == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		c = J
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		c = J
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = J
	goto a
ax:
	bf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto ay
	}
	aZ = 693
	U = l
	goto n
U:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	o = dG
	goto c
az:
	eE = m.G18
	if q == eE {
		goto V
	}
	eF = m.G17
	if q == eF {
		goto V
	}
	eG = m.G5
	if q != eG {
		goto aJ
	}
V:
	eH = m.G18
	b7 = base.B2i32(q == eH)
aK:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if b7 == 0 {
		goto aL
	}
	eJ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[152])))
	if ag == 0 {
		goto aM
	}
	eK = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, b8)
	a = m.M
	t = eK
aN:
	if t != 0 {
		goto aO
	}
	o = 699
	goto c
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bk + 1
aP:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
aQ:
	eg = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	aa = v
	g = eg
	h = ax
	goto aD
aE:
	ek = m.Env.PyObject_GetAttr(m, d, bm)
	a = m.M
	e = ek
	goto aF
d:
	K = *(*int32)(unsafe.Add(a, uint32(r)+88))
	eo = m.G42
	if K == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(K)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eo)))
	if x != s {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = 0
	ad = K
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ez = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bP {
		goto aT
	}
	eA = m.G17
	*(*int32)(unsafe.Add(a, uint32(eA))) = bP + 1
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aa
	if ae == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	eB = m.G17
	if g == 0 {
		c = eB
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	eC = m.G17
	if 1073741823 < bV {
		c = eC
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	eD = m.G17
	if bW != 0 {
		c = eD
		goto a
	}
	dJ = g
	goto O
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto d
	}
	ay = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		bF = ay
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE
aU:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
g:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+92))
	af = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aa
	if af == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b2 = 695
	if g == 0 {
		o = b2
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		o = b2
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	b5 = 695
	if b4 != 0 {
		o = b5
		goto c
	}
	dG = b5
	dH = g
	goto U
aR:
	ep = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if bH&67108864 == 0 {
		goto aV
	}
	eq = Fn3474(m, x, s)
	a = m.M
	aC = eq
W:
	if aC == 0 {
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(r)+88))
	ac = ey
X:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = bM
	if ac == bM {
		goto q
	}
	ad = ac
	goto aS
aV:
	er = *(*int32)(unsafe.Add(a, uint32(x)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto h
	}
	if -1 < bH {
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if et&1073741824 == 0 {
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eu&64 == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aW
	}
	bI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bI < 1 {
		goto g
	}
	bJ = bI
	aA = az + 16
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ev == s {
		ac = K
		goto X
	}
	bK = bJ + -1
	if bK == 0 {
		goto g
	}
	bJ = bK
	aA = aA + 4
	goto aX
h:
	ex = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	aC = ex
	goto W
aW:
	aB = x
aY:
	if aB == 0 {
		goto aZ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bL != s {
		aB = bL
		goto aY
	}
	ac = K
	goto X
aZ:
	ew = m.G24
	aC = base.B2i32(s == ew)
	goto W
aJ:
	b6 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto aK
	}
	o = 698
	goto c
v:
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dE {
		c = S
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dF
	if dF != 0 {
		c = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = S
	goto a
Y:
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	dD = m.G1
	Fn3457(m, dD+65477, dA, dD+4472)
	a = m.M
	aY = 0
	if aX == aY {
		c = aY
		goto a
	}
	S = aY
	T = aX
	goto v
aa:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aF = eZ
a0:
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	if z == 0 {
		goto a1
	}
	e0 = m.G5
	if z != e0 {
		goto a2
	}
a1:
	cw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if cw != 0 {
		aF = cw
		goto a0
	}
	aG = 0
	A = aG
	i = aG
	j = aG
a3:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		aJ = aI
		goto a4
	}
	cz = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	aJ = cz
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e2 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[150])))
	if B == 0 {
		goto a5
	}
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cA + 1
a6:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[153])))
	C = m.Env.PyObject_VectorcallMethod(m, e4, b+56, int32(-2147483647), B)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if C == 0 {
		goto i
	}
	if j == 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if A == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[154])))
	aK = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[155])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aK, e6)
	a = m.M
	if O == 0 {
		goto a7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cM {
		p = O
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cM + 1
	p = O
ad:
	fq = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[156])))
	fr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if dm == 0 {
		goto a8
	}
	fs = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, C, dl)
	a = m.M
	I = fs
a9:
	if I != 0 {
		goto ba
	}
	dA = 708
	an = p
	aX = C
	goto Y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto ae
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		goto af
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if t != G {
		goto aa
	}
	ct = m.G17
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		c = ct
		goto a
	}
	cv = m.G17
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	c = cv
	goto a
aL:
	eR = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[157])))
	if ag == 0 {
		goto bb
	}
	eS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, d, cd)
	a = m.M
	y = eS
bc:
	if y != 0 {
		goto bd
	}
	o = 702
	goto c
aM:
	eL = m.Env.PyObject_GetAttr(m, d, b8)
	a = m.M
	t = eL
	goto aN
aO:
	b9 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[154])))
	aD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[158])))
	eN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aD, eN)
	a = m.M
	if L == 0 {
		goto be
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ca {
		G = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ca + 1
	G = L
	goto z
be:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto ag
	}
	eO = m.G22
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cb, eP)
	a = m.M
	if eQ != 0 {
		goto bf
	}
	aZ = 699
	U = t
	goto n
ag:
	cc = Fn3476(m, aD)
	a = m.M
	if cc != 0 {
		G = cc
		goto z
	}
	aZ = 699
	U = t
	goto n
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bb:
	eT = m.Env.PyObject_GetAttr(m, d, cd)
	a = m.M
	y = eT
	goto bc
bd:
	ce = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[154])))
	aE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[158])))
	eV = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eU, aE, eV)
	a = m.M
	if N == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		F = N
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cf + 1
	F = N
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ci {
		goto ai
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	if cj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto aj
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if y != F {
		goto aa
	}
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		c = cm
		goto a
	}
	co = m.G17
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	c = co
	goto a
ak:
	dA = 702
	an = y
	aX = 0
	goto Y
bg:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bh
	}
	eW = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cg, eX)
	a = m.M
	if eY == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ch = Fn3476(m, aE)
	a = m.M
	if ch == 0 {
		goto ak
	}
	F = ch
	goto ah
a2:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cx + 1
bi:
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cy + 1
bj:
	e1 = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	i = e1
	j = aH
	goto a3
A:
	dz = m.G1
	Fn3457(m, dz+65477, 708, dz+4472)
	a = m.M
	S = 0
	T = C
	goto v
a7:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bk
	}
	fn = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, dj, fo)
	a = m.M
	if fp == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	dk = Fn3476(m, aK)
	a = m.M
	if dk == 0 {
		goto A
	}
	p = dk
	goto ad
i:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+88))
	if cO != 0 {
		goto bl
	}
	f = 0
bm:
	e8 = m.G42
	D = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = m.G9
	if f == D {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(e9)))
	if f == n {
		goto B
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+84))
	if -1 < fb {
		goto al
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fc&64 == 0 {
		goto al
	}
	if D == 0 {
		goto bn
	}
	P = 1
	if f == D {
		k = P
		goto b
	}
	if f == n {
		k = P
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aL != 0 {
		goto bo
	}
	aM = f
bp:
	if aM == 0 {
		goto bq
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cP != D {
		aM = cP
		goto bp
	}
	k = P
b:
	ah = k
C:
	cY = ah
br:
	if cY == 0 {
		goto bs
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cZ
	if ai == cZ {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	fi = m.G17
	c2 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < c2 {
		goto bt
	}
	fj = m.G17
	*(*int32)(unsafe.Add(a, uint32(fj))) = c2 + 1
bt:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = A
	if aj == 0 {
		goto E
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		goto F
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c7
	if c7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	fk = m.G17
	if i == 0 {
		c = fk
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	fl = m.G17
	if 1073741823 < c8 {
		c = fl
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	fm = m.G17
	if c9 == 0 {
		dJ = i
		goto O
	}
	c = fm
	goto a
a5:
	if 1073741823 < aJ {
		goto i
	}
	cN = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
bl:
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	f = e7
	goto bm
bs:
	da = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = A
	if ak == 0 {
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < db {
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dc
	if dc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	df = 705
	if i == 0 {
		o = df
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		o = df
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	di = 705
	if dh == 0 {
		dG = di
		dH = i
		goto U
	}
	o = di
	goto c
al:
	fg = m.Env.PyErr_GivenExceptionMatches(m, f, D)
	a = m.M
	if fg != 0 {
		goto B
	}
	fh = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	cY = fh
	goto br
bn:
	cT = 1
	if f == n {
		k = cT
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aR == 0 {
		goto bu
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if 1 <= cU {
		goto bv
	}
	ah = 0
	goto C
bq:
	fd = m.G24
	if D == fd {
		k = P
		goto b
	}
	aQ = f
bw:
	if aQ == 0 {
		goto bx
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if cS != n {
		aQ = cS
		goto bw
	}
	k = P
	goto b
bo:
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if !(1 <= cQ) {
		ah = 0
		goto C
	}
	aN = aL + 16
	aO = cQ + -1
by:
	cR = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = base.B2i32(cR == D) | base.B2i32(cR == n)
	if aP != 0 {
		k = aP
		goto b
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto by
	}
	k = aP
	goto b
bx:
	fe = m.G24
	ah = base.B2i32(n == fe)
	goto C
bu:
	aU = f
bz:
	if aU == 0 {
		goto bA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if cX != n {
		aU = cX
		goto bz
	}
	k = cT
	goto b
bv:
	aS = aR + 16
	aT = cU + -1
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	cW = base.B2i32(cV == n)
	if cV == n {
		k = cW
		goto b
	}
	if aT != 0 {
		aS = aS + 4
		aT = aT + -1
		goto bB
	}
	k = cW
	goto b
bA:
	ff = m.G24
	k = base.B2i32(n == ff)
	goto b
a8:
	ft = m.Env.PyObject_GetAttr(m, C, dl)
	a = m.M
	I = ft
	goto a9
ba:
	fu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fv = m.G12
	if fu == fv {
		goto bC
	}
	al = -2147483647
	u = 0
	E = p
	am = b + 60
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	dr = 0
	ds = Fn3468(m, E, am, al, dr)
	a = m.M
	if u == dr {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	if ds != 0 {
		S = ds
		T = C
		goto v
	}
	goto A
bC:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dn + 1
bD:
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = do + 1
bE:
	aV = 2
	aW = b + 56
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		al = aV
		u = R
		E = Q
		am = aW
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		al = aV
		u = R
		E = Q
		am = aW
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	al = aV
	u = R
	E = Q
	am = aW
	goto I
}
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, b, bc, dB, ao, bd, aJ, be, aK, bf, aL, dC, dD, aM, bg, aN int32
	var bh, ap, dE, dF, dG, aO, dH, dI, bi, aP, aQ, bj, dJ, bk, bl, aR int32
	var C, D, dK, dL, dM, dN, bm, bn, f, u, bo, dO, dP, v, bp, dQ int32
	var dR, c, aS, K, bq, br, bs, bt, dS, dT, w, dU, dV, d, bu, L int32
	var bv, bw, bx, aq, dW, aT, x, dX, by, aU, bz, aV, bA, dY, E, o int32
	var p, bB, bC, dZ, d0, N, O, bD, bE, aW, aX, bF, bG, k, ar, as int32
	var l, d1, d2, y, bH, F, bI, bJ, bK, bL, bM, bN, bO, d3, d4, G int32
	var P, bP, bQ, aY, aZ, bR, bS, r, at, au, z, bT, e, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, A, b3, b4, a0, b5, b6, av, b7, B, d5 int32
	var b8, d6, d7, d8, d9, ea, a1, b9, a2, ca, eb, cb, a3, cc, ec, ed int32
	var a4, cd, s, ce, ee, cf, ef, cg, eg, eh, H, ch, ei, ej, Q, ci int32
	var cj, ck, ek, cl, cm, R, cn, q, a5, el, co, cp, a6, cq, S, cr int32
	var a7, cs, ct, cu, cv, cw, cx, cy, cz, em, en, n, cA, cB, cC, cD int32
	var eo, ep, eq, er, cE, cF, cG, cH, es, T, et, eu, ev, a8, cI, U int32
	var a9, ew, ex, V, cJ, cK, aw, ey, ez, I, cL, cM, ba, cN, cO, cP int32
	var W, cQ, X, cR, cS, cT, ax, cU, cV, cW, cX, cY, cZ, J, ay, az int32
	var eA, eB, aA, c0, c1, c2, c3, c4, c5, bb, t, c6, aB, c7, c8, c9 int32
	var da, Y, db, dc, g, h, i, j, dd, Z, aa, ab, ac, ad, de, df int32
	var ae, af, ag, ah, aC, dg, dh, aD, di, dj, dk, ai, aj, ak, al, dl int32
	var dm, dn, do, dp, dq, aE, dr, ds, aF, dt, du, am, aG, eC, eD, eE int32
	var aH, dv, dw, aI, dx, dy, dz, an int32
	var eF int64
	_, _, _ = dG, eB, eE
	dA = m.G0
	b = dA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dB
	eF = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	if l3 == 0 {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto M
	}
	bd = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto N
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 53216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 27635
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ap+124861, b)
	a = m.M
d:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aI == 0 {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dx {
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dy
	if dy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	dz = m.G1
	Fn3457(m, dz+53203, 1472, dz+4472)
	a = m.M
	an = 0
e:
	m.G0 = b + 112
	return an
c:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH == 0 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dv {
		goto d
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dw
	if dw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG + 53216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG + 27635
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, aG+124861, b+32)
	a = m.M
	goto c
am:
	am = C + 2
	goto b
an:
	am = C + 3
	goto b
f:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	bo = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[162])))
	v = Fn3452(m, dP, b+72, 1)
	a = m.M
	if v != 0 {
		goto ao
	}
	bp = 0
	g = bp
	h = u
	i = bp
	j = 1475
a:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dd == 0 {
		ae = g
		af = h
		ag = i
		ah = j
		goto g
	}
	Z = g
	aa = dd
	ab = h
	ac = i
	ad = j
O:
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		ae = Z
		af = ab
		ag = ac
		ah = ad
		goto g
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		ae = Z
		af = ab
		ag = ac
		ah = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ae = Z
	af = ab
	ag = ac
	ah = ad
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	dk = m.G1
	Fn3457(m, dk+53203, ah, dk+4472)
	a = m.M
	ai = ae
	aj = 0
	ak = af
	al = ag
ap:
	if ai == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if al == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dn {
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = do
	if do != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto q
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dr {
		goto r
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ds
	if ds != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		an = aj
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dt {
		an = aj
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = du
	if du != 0 {
		an = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	an = aj
	goto e
P:
	bi = (2 - l2) & 3
	if bi == 0 {
		aR = l2
		goto aq
	}
	aP = l2
	aQ = b + 64 + l2<<2
	bj = bi
ar:
	dJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dJ == 0 {
		am = aP
		goto b
	}
	bk = aP + 1
	bl = bj + -1
	if bl != 0 {
		aP = bk
		aQ = aQ + 4
		bj = bl
		goto ar
	}
	aR = bk
aq:
	if uint32(l2+1) < 3 {
		goto f
	}
	C = aR
	D = b + 64 + aR<<2
as:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if dK == 0 {
		am = C
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dL != 0 {
		goto at
	}
	am = C + 1
	goto b
aj:
	aO = 0
	dH = m.G1
	dI = Fn3584(m, l3, bd, b+72, aO, b+64, l2, ao, dH+53216, aO)
	a = m.M
	if dI < aO {
		goto c
	}
	goto P
M:
	if l2 != 2 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto f
N:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = 0
	dC = m.G1
	dD = Fn3584(m, l3, bd, b+72, aL, b+64, l2, ao, dC+53216, aL)
	a = m.M
	if dD < aL {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto P
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto N
at:
	dM = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dM == 0 {
		goto am
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dN == 0 {
		goto an
	}
	bm = C + 4
	if bm != 2 {
		C = bm
		D = D + 16
		goto as
	}
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[161])))
	c = Fn3454(m, v, dR)
	a = m.M
	if c == 0 {
		aS = 0
		Z = aS
		aa = v
		ab = aS
		ac = aS
		ad = 1475
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	if K == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[164])))
	w = Fn3452(m, dT, b+72, 1)
	a = m.M
	if w == 0 {
		g = c
		h = bs
		i = 0
		j = 1476
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[163])))
	d = Fn3454(m, w, dV)
	a = m.M
	if d == 0 {
		bu = 0
		Z = c
		aa = w
		ab = bu
		ac = bu
		ad = 1476
		goto O
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	if L == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	bx = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aT = dW
ay:
	x = *(*int32)(unsafe.Add(a, uint32(aT)))
	if x == 0 {
		goto az
	}
	dX = m.G5
	if x != dX {
		goto aA
	}
az:
	by = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if by != 0 {
		aT = by
		goto ay
	}
	aU = 0
	E = aU
	o = aU
	p = aU
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
aD:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = m.G12
	if dZ == d0 {
		goto aE
	}
	k = 0
	ar = bx
	as = -2147483647
	l = d
u:
	d1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	d2 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[165])))
	if y == 0 {
		goto aF
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bH + 1
aG:
	F = m.Env.PyObject_Vectorcall(m, l, ar, as, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	if k == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	if F != 0 {
		goto aH
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	A = bO
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	if A == a0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto h
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	av = 1478
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if b7 == 0 {
		t = av
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if B == c {
		goto x
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	if b8&67108864 == 0 {
		goto aI
	}
	d6 = Fn3474(m, B, c)
	a = m.M
	a4 = d6
V:
	if a4 == 0 {
		t = av
		goto i
	}
x:
	cd = m.G1
	Fn3457(m, cd+53203, 1478, cd+4472)
	a = m.M
	Fn3458(m, aq, b+108, b+104, b+100)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ce + 1
aJ:
	ee = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[166])))
	ef = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cg == 0 {
		goto aK
	}
	eg = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, s, cf)
	a = m.M
	H = eg
aL:
	if H == 0 {
		goto j
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	ei = m.G9
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	Q = Fn3468(m, ej, b+76, -2147483647, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	if Q == 0 {
		goto j
	}
	ck = 0
	ek = m.G5
	Fn3505(m, Q, ck, ck, ek)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(R)+92))
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = a5
	if q == a5 {
		goto aM
	}
	el = m.G5
	if q != el {
		goto aN
	}
aM:
	if q == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cP = 0
	W = cP
	cQ = a5
	X = cP
aO:
	Fn3458(m, R, b+96, b+92, b+88)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto X
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	cT = *(*int32)(unsafe.Add(a, uint32(R)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cQ
	if ax == 0 {
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	if X == 0 {
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		goto Y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if eA == J {
		goto Y
	}
	eB = m.Env.PyException_SetTraceback(m, az, J)
	a = m.M
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(R)+88))
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = az
	if aA == 0 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	if ay == 0 {
		goto D
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c2 {
		goto D
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3
	if c3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	if J == 0 {
		goto E
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c5
	if c5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	t = 1480
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = E
	if aB == 0 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
F:
	if o == 0 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	Y = 0
	if p == Y {
		g = c
		h = Y
		i = d
		j = t
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		g = c
		h = Y
		i = d
		j = t
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		g = c
		h = Y
		i = d
		j = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = c
	h = Y
	i = d
	j = t
	goto a
aA:
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bz + 1
aP:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bA + 1
aQ:
	dY = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	E = x
	o = aV
	p = dY
	goto aB
aE:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bD + 1
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
aS:
	aW = 2
	aX = b + 72
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		k = O
		ar = aX
		as = aW
		l = N
		goto u
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		k = O
		ar = aX
		as = aW
		l = N
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = O
	ar = aX
	as = aW
	l = N
	goto u
aT:
	if o == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto I
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if p == 0 {
		goto J
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto J
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cy + 1
aU:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	n = m.Env.PyObject_VectorcallMethod(m, en, b+72, int32(-2147483647), cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = 1481
	if n == cC {
		g = c
		h = e
		i = d
		j = cD
		goto a
	}
	eo = m.G18
	if n == eo {
		goto aa
	}
	ep = m.G17
	if n == ep {
		goto aa
	}
	eq = m.G5
	if n != eq {
		goto aV
	}
aa:
	er = m.G18
	cF = base.B2i32(n == er)
aW:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if cF != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	es = m.G1
	T = m.Env.PyObject_Repr(m, bn)
	a = m.M
	if T != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
aZ:
	ae = c
	af = e
	ag = d
	ah = 1482
	goto g
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		A = k
		goto w
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		A = k
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = k
	goto w
aH:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = m.G12
	if d3 == d4 {
		goto a0
	}
	r = 0
	at = -2147483647
	au = bx
	z = f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	bT = 0
	e = Fn3468(m, z, au, at, bT)
	a = m.M
	if r == bT {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto ac
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto ad
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if e != 0 {
		goto aT
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	goto h
a0:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bP + 1
a1:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	aY = 2
	aZ = b + 72
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		r = P
		at = aY
		au = aZ
		z = G
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		r = P
		at = aY
		au = aZ
		z = G
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = P
	at = aY
	au = aZ
	z = G
	goto K
aI:
	d7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	if -1 < d8 {
		goto k
	}
	if -1 < b8 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if d9&1073741824 == 0 {
		goto k
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ea&64 == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a1 == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if b9 < 1 {
		t = av
		goto i
	}
	a2 = a1 + 16
	ca = b9
a4:
	eb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eb == c {
		goto x
	}
	cb = ca + -1
	if cb == 0 {
		t = av
		goto i
	}
	a2 = a2 + 4
	ca = cb
	goto a4
k:
	ed = m.Env.PyErr_GivenExceptionMatches(m, B, c)
	a = m.M
	a4 = ed
	goto V
a3:
	a3 = B
a5:
	if a3 == 0 {
		goto a6
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cc != c {
		a3 = cc
		goto a5
	}
	goto x
a6:
	ec = m.G24
	a4 = base.B2i32(c == ec)
	goto V
aK:
	eh = m.Env.PyObject_GetAttr(m, s, cf)
	a = m.M
	H = eh
	goto aL
aN:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cq {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cq + 1
a7:
	S = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if S != 0 {
		goto a8
	}
	a7 = 0
ae:
	W = a7
	cQ = q
	X = a6
	goto aO
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cr {
		a7 = S
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cr + 1
	a7 = S
	goto ae
aV:
	cE = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cE < 0 {
		g = c
		h = e
		i = d
		j = cD
		goto a
	}
	cF = cE
	goto aW
af:
	a9 = 1482
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[168])))
	V = m.Env.PyUnicode_Concat(m, ex, U)
	a = m.M
	if V == 0 {
		g = c
		h = e
		i = d
		j = a9
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto ag
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	ey = m.G9
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	I = Fn3468(m, ez, b+76, -2147483647, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	cL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	if I == 0 {
		g = c
		h = e
		i = d
		j = a9
		goto a
	}
	ba = 0
	Fn3505(m, I, ba, ba, ba)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto ai
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = c
	h = e
	i = d
	j = a9
	goto a
aX:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cI + 1
a9:
	ai = c
	aj = e
	ak = e
	al = d
	goto ap
aY:
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[169])))
	eu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ev = m.G27
	if eu == ev {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
		U = T
		goto af
	}
	a8 = Fn3608(m, T, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if a8 == 0 {
		goto aZ
	}
	U = a8
	goto af
}
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a8, b, f, U, a9, t, V, D, W, E, X, ba, bb, F, Y int32
	var G, Z, u, bc, bd, be, bf, bg, aa, H, I, ab, bh, ac, ad, J int32
	var h, i, bi, bj, bk, bl, ae, bm, g, af, bn, ag, bo, ah, bp, bq int32
	var c, br, bs, bt, bu, ai, aj, bv, v, bw, bx, by, ak, K, bz, bA int32
	var l, L, al, am, N, bB, bC, n, an, ao, ap, aq, ar, as, bD, at int32
	var bE, au, bF, bG, d, O, P, o, bH, bI, Q, R, av, aw, ax, ay int32
	var p, j, az, aA, aB, aC, aD, S, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, e, w, aP, aQ, aR, T, aS, q, aT, aU, k, x, aV int32
	var aW, y, aX, aY, aZ, a0, r, z, bJ, bK, bL, A, a1, a2, B, a3 int32
	var a4, a5, a6, a7, s int32
	var bM int64
	_, _ = be, bL
	C = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == C {
		s = C
		goto c
	}
	U = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bM = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto m
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+124861, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a7 = m.G1
	Fn3936(m, a7+45796, 389, a7+2454)
	a = m.M
	s = C
c:
	m.G0 = b + 96
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 45847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, z+124861, b+32)
	a = m.M
	goto d
E:
	r = h + 2
	goto b
F:
	r = h + 3
	goto b
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[172])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == af {
		goto G
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	c = bp
H:
	if c != 0 {
		goto I
	}
	e = 393
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aR = m.G1
	Fn3936(m, aR+45796, e, aR+2454)
	a = m.M
	T = 0
	if c == T {
		k = T
		goto i
	}
	q = T
p:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		k = q
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		k = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = q
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aZ {
		s = k
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = k
	goto c
q:
	aa = (2 - l2) & 3
	if aa == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 80 + l2<<2
	ab = aa
K:
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == 0 {
		r = H
		goto b
	}
	ac = H + 1
	ad = ab + -1
	if ad != 0 {
		H = ac
		I = I + 4
		ab = ad
		goto K
	}
	J = ac
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = J
	i = b + 80 + J<<2
L:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if bi == 0 {
		r = h
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bj != 0 {
		goto M
	}
	r = h + 1
	goto b
B:
	bf = m.G1
	bg = Fn4020(m, l3, V, b+64, f, b+80, l2, t, bf+45847, 1)
	a = m.M
	if bg < 0 {
		goto d
	}
	goto q
m:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	ba = m.G1
	bb = Fn4020(m, l3, V, b+64, f, b+80, l2, t, ba+45847, 1)
	a = m.M
	if bb < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto n
M:
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bk == 0 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bl == 0 {
		goto F
	}
	ae = h + 4
	if ae != 2 {
		h = ae
		i = i + 16
		goto L
	}
	goto f
G:
	bq = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	c = bq
	goto H
r:
	aS = m.G1
	Fn3936(m, aS+45796, 395, aS+2454)
	a = m.M
	q = 0
	goto p
I:
	br = m.G18
	if c == br {
		goto s
	}
	bs = m.G17
	if c == bs {
		goto s
	}
	bt = m.G5
	if c != bt {
		goto R
	}
s:
	bu = m.G18
	aj = base.B2i32(c == bu)
S:
	if aj != 0 {
		goto T
	}
	bv = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto r
R:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto S
	}
	e = 394
	goto a
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e = aO
	goto a
T:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[173])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto V
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, g, at)
	a = m.M
	d = bF
W:
	O = 396
	if d == 0 {
		e = O
		goto a
	}
	P = m.Env.PyNumber_TrueDivide(m, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if P == 0 {
		goto u
	}
	o = m.Env.PyDict_Copy(m, f)
	a = m.M
	if o == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G12
	if bH == bI {
		goto X
	}
	p = d
	j = 0
	az = b + 68
	aA = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aB = m.Env.PyObject_VectorcallDict(m, p, az, aA, o)
	a = m.M
	if j == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aB == 0 {
		e = O
		goto a
	}
	q = aB
	goto p
U:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[174])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = m.G27
	if bx != by {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
aa:
	K = 395
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[175])))
	l = Fn4066(m, b+92, bA)
	a = m.M
	if l == 0 {
		e = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto y
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = am
	if am != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bB = m.G9
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = Fn3935(m, bC, b+68, -2147483647, N)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if n == 0 {
		e = K
		goto a
	}
	ap = 0
	Fn3969(m, n, ap, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = K
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 395
	if ar == 0 {
		aN = n
		aO = as
		goto t
	}
	e = as
	goto a
Z:
	ak = Fn4064(m, v, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if ak == 0 {
		goto r
	}
	goto aa
V:
	bG = m.Env.PyObject_GetAttr(m, g, at)
	a = m.M
	d = bG
	goto W
u:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		e = O
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 396
	if aL != 0 {
		e = aM
		goto a
	}
	aN = d
	aO = aM
	goto t
X:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	p = Q
	j = R
	az = b + 64
	aA = 2
	goto Y
}
func Fn4645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, dU, b, dV, aD, aE, a8, dW, dX, x, an, dY, dZ, d0, ao, a9 int32
	var c, aF, ba, aG, d1, bb, d2, aH, d3, Q, bc, ap, d4, d5, d6, bd int32
	var be, bf, d7, d8, d9, ea, eb, bg, ec, ed, bh, ee, aI, ef, R, bi int32
	var bj, eg, eh, ei, bk, bl, ej, ek, aq, bm, bn, bo, bp, l, el, bq int32
	var em, br, en, eo, g, bs, bt, bu, ep, aJ, eq, S, bv, bw, er, es int32
	var et, bx, n, by, eu, aK, ev, T, bz, bA, ew, ex, ey, bB, y, ez int32
	var eA, aL, aM, bC, bD, bE, bF, bG, bH, z, K, bI, eB, A, bJ, ar int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, v, as, h, bW int32
	var eC, eD, bX, bY, bZ, at, eE, b0, eF, au, aN, av, aw, b1, ax, e int32
	var U, i, f, eG, eH, b2, eI, aO, b3, aP, b4, b5, aQ, aR, b6, b7 int32
	var eJ, eK, eL, b8, b9, ca, cb, cc, cd, aS, V, d, ce, cf, cg, ch int32
	var eM, eN, j, ci, cj, ck, eO, eP, eQ, eR, cl, cm, cn, co, eS, eT int32
	var eU, cp, eV, eW, B, eX, cq, cr, C, D, cs, ct, o, p, cu, cv int32
	var cw, cx, cy, q, cz, eY, aT, eZ, W, cA, cB, e0, e1, e2, cC, k int32
	var cD, e3, aU, e4, X, cE, cF, e5, e6, e7, cG, L, e8, e9, aV, aW int32
	var cH, cI, cJ, cK, N, cL, cM, Y, r, cN, cO, cP, cQ, cR, cS, cT int32
	var fa, aX, fb, Z, cU, cV, fc, fd, fe, cW, s, ff, fg, aY, aZ, cX int32
	var cY, cZ, c0, O, aa, c1, c2, ay, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, fh, a0, dc, dd, de, df, dg, dh, a1, a2, az, ab, ac, ad, di int32
	var dj, dk, a3, dl, dm, dn, do, dp, dq, dr, ds, dt, E, F, G, H int32
	var ae, af, ag, ah, ai, du, dv, aA, I, aB, J, dw, dx, dy, dz, dA int32
	var dB, t, fi, fj, a4, a5, dC, dD, dE, dF, P, aj, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, a6, ak, al, dP, u, w, dQ, dR, aC, dS, dT int32
	var am int32
	var fk int64
	_, _ = d0, d6
	a7 = 0
	dU = m.G0
	b = dU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dV = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	if l3 == a7 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto a
	}
	if aD == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 56712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 125320
	d4 = m.G15
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ap+124861, b)
	a = m.M
a:
	dB = m.G1
	Fn4518(m, dB+56651, 335, dB+3249)
	a = m.M
	am = 0
g:
	m.G0 = b + 80
	return am
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC == 0 {
		am = u
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		am = u
		goto g
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		am = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	am = u
	goto g
d:
	dP = m.G1
	Fn4518(m, dP+56651, ak, dP+3249)
	a = m.M
	u = 0
	w = al
	goto b
k:
	ak = 345
	al = a6
	goto d
l:
	fi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fj = m.G12
	if fi == fj {
		goto as
	}
	P = 0
	aj = t
	dG = b + 68
	dH = -2147483648
at:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	dJ = Fn4517(m, aj, dG, dH)
	a = m.M
	if P == dI {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	dO = m.G5
	if dJ != 0 {
		u = dJ
		w = dO
		goto b
	}
	a6 = dO
	goto k
au:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+87)))
	if ed&32 != 0 {
		goto av
	}
	bh = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[177])))
	aI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[178])))
	ef = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aI, ef)
	a = m.M
	if R == 0 {
		goto aw
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		l = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	l = R
D:
	el = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[179])))
	em = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if br == 0 {
		goto ax
	}
	en = m.T0[br].(func(*base.Module, int32, int32) int32)(m, l, bq)
	a = m.M
	g = en
ay:
	if g != 0 {
		goto az
	}
	a1 = l
	a2 = 0
E:
	az = a1
	ab = 0
	ac = a2
	ad = 0
aA:
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	dk = 348
	a3 = 0
	if ab == a3 {
		E = dk
		F = a3
		G = ac
		H = ad
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		E = dk
		F = a3
		G = ac
		H = ad
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	dn = 348
	do = 0
	if dm != 0 {
		E = dn
		F = do
		G = ac
		H = ad
		goto e
	}
	dp = dn
	dq = do
	dr = ab
	ds = ac
	dt = ad
aB:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	E = dp
	F = dq
	G = ds
	H = dt
e:
	if G == 0 {
		aA = E
		I = F
		aB = c
		J = H
		goto n
	}
	ae = E
	af = F
	ag = c
	ah = G
	ai = H
G:
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		aA = ae
		I = af
		aB = ag
		J = ai
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		aA = ae
		I = af
		aB = ag
		J = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aA = ae
	I = af
	aB = ag
	J = ai
n:
	if J == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	dA = m.G1
	Fn4518(m, dA+56651, aA, dA+3249)
	a = m.M
	u = 0
	w = aB
	goto b
aC:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aD
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.G5
	ea = m.Env.PyErr_GivenExceptionMatches(m, bf, d8)
	a = m.M
	if ea == 0 {
		a6 = d9
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	eb = m.G5
	bg = Fn4521(m, aH)
	a = m.M
	if bg != 0 {
		t = bg
		goto l
	}
	a6 = eb
	goto k
aE:
	if x == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		aG = aF
		goto aF
	}
	ba = aF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	aG = ba
aF:
	d1 = m.G5
	if c != d1 {
		goto au
	}
	bb = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[177])))
	aH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[180])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aH, d3)
	a = m.M
	if Q == 0 {
		goto aC
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bc {
		t = Q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc + 1
	t = Q
	goto l
z:
	if l2 != 1 {
		goto ar
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	c = ao
	goto q
A:
	dW = m.G1
	dX = Fn4602(m, l3, l1+l2<<2, b+64, b+60, l2, aD, dW+56712)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dX < 0 {
		goto aE
	}
	if l2 != 0 {
		c = x
		goto q
	}
	if x != 0 {
		c = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 56712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 125320
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, an+124861, b+32)
	a = m.M
	goto a
aq:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto A
H:
	dh = 0
	ae = 348
	af = dh
	ag = c
	ah = g
	ai = dh
	goto G
I:
	dg = m.G1
	Fn4518(m, dg+56651, df, dg+3249)
	a = m.M
	u = 0
	w = c
	goto b
f:
	cz = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[177])))
	aT = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[181])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aT, eZ)
	a = m.M
	if W == 0 {
		goto aI
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		k = W
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cA + 1
	k = W
J:
	cD = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[177])))
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[180])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aU, e4)
	a = m.M
	if X == 0 {
		goto aJ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		L = X
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cE + 1
	L = X
K:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e9 = m.G12
	if e8 == e9 {
		goto aK
	}
	N = 0
	cL = b + 68
	cM = -2147483646
	Y = k
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	r = Fn4517(m, Y, cL, cM)
	a = m.M
	if N == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto M
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if r == 0 {
		goto s
	}
	cT = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[177])))
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[182])))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aX, fb)
	a = m.M
	if Z == 0 {
		goto aM
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cU {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU + 1
	s = Z
N:
	ff = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fg = m.G12
	if ff == fg {
		goto aN
	}
	O = 0
	aa = s
	c1 = b + 68
	c2 = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	ay = Fn4517(m, aa, c1, c2)
	a = m.M
	if O == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	if c6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	if ay == 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c8
	if c8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c9 <= 1073741823 {
		goto aP
	}
	u = r
	w = q
	goto b
Q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = cy
	goto f
av:
	if 1073741823 < aG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
aQ:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto R
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if aq != 0 {
		goto aR
	}
	ak = 353
	al = c
	goto d
aw:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto S
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bj, eh)
	a = m.M
	if ei != 0 {
		goto aS
	}
	ak = 348
	al = c
	goto d
S:
	bk = Fn4521(m, aI)
	a = m.M
	if bk != 0 {
		l = bk
		goto D
	}
	ak = 348
	al = c
	goto d
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		q = aq
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		q = aq
		goto f
	}
	cy = aq
	goto Q
ax:
	eo = m.Env.PyObject_GetAttr(m, l, bq)
	a = m.M
	g = eo
	goto ay
az:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	bu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[177])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[184])))
	eq = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aJ, eq)
	a = m.M
	if S == 0 {
		goto aT
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		n = S
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bv + 1
	n = S
U:
	by = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[177])))
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[185])))
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aK, ev)
	a = m.M
	if T == 0 {
		goto aU
	}
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		y = T
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bz + 1
	y = T
V:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G12
	if ez == eA {
		goto aV
	}
	bG = b + 64 | 4
	bH = -2147483646
	z = 0
	K = g
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bI = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eB
	A = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[187])))
	if A == 0 {
		az = n
		ab = z
		ac = K
		ad = y
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ + 1
aX:
	ar = m.Env.PyObject_Vectorcall(m, K, bG, bH, A)
	a = m.M
	if z == 0 {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto W
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	if ar != 0 {
		goto aY
	}
	df = 348
	goto I
aT:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aZ
	}
	er = m.G22
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bw, es)
	a = m.M
	if et == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bx = Fn4521(m, aJ)
	a = m.M
	if bx == 0 {
		goto H
	}
	n = bx
	goto U
aU:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto a0
	}
	ew = m.G22
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bA, ex)
	a = m.M
	if ey == 0 {
		a1 = n
		a2 = g
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bB = Fn4521(m, aK)
	a = m.M
	if bB == 0 {
		a1 = n
		a2 = g
		goto E
	}
	y = bB
	goto V
aV:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bC + 1
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bD + 1
a2:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto aa
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	bG = b + 64
	bH = 3
	z = aM
	K = aL
	goto aW
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bU {
		goto ab
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bV
	if bV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		df = 349
		goto I
	}
	as = 0
	h = m.Env.PyObject_Dir(m, c)
	a = m.M
	if h == as {
		o = as
		p = as
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eC = m.G14
	if bW == eC {
		goto a3
	}
	eD = m.G13
	if bW != eD {
		goto a4
	}
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if bX <= 1073741823 {
		goto a5
	}
	ax = 0
	e = h
	U = 0
w:
	i = ax
	f = 0
h:
	if U != 0 {
		goto a6
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = m.G14
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eG != eH {
		goto a7
	}
	if b2 <= i {
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(eI+i<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if b3 < 1073741824 {
		b5 = b3
		aQ = aO
		goto ac
	}
	aR = aO
ad:
	V = i + 1
	d = aR
a8:
	if f == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
a9:
	ch = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483646), int32(0))
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	ck = 0
	if j != 0 {
		goto ba
	}
	C = d
	D = ck
j:
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		o = e
		p = D
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		o = e
		p = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	p = D
c:
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		E = 349
		F = o
		G = p
		H = as
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	cw = 349
	cx = 0
	if cv != 0 {
		E = cw
		F = o
		G = p
		H = cx
		goto e
	}
	dp = cw
	dq = o
	dr = v
	ds = p
	dt = cx
	goto aB
af:
	if 1073741823 < aN {
		ax = au
		e = av
		U = aw
		goto w
	}
	b1 = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		ax = au
		e = av
		U = aw
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ax = au
	e = av
	U = aw
	goto w
a4:
	at = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if at != 0 {
		goto bb
	}
	o = 0
	p = h
	goto c
a5:
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	bZ = 0
	au = bZ
	aN = bY
	av = h
	aw = bZ
	goto af
bb:
	eE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eE)+112))
	if b0 == 0 {
		o = at
		p = h
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	au = -1
	aN = eF
	av = at
	aw = b0
	goto af
bc:
	aS = 0
	if f == aS {
		o = e
		p = aS
		goto c
	}
	C = f
	D = aS
	goto j
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto ag
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if f == 0 {
		goto y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		q = v
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd == 0 {
		cy = v
		goto Q
	}
	q = v
	goto f
a6:
	b6 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b6 != 0 {
		V = i
		d = b6
		goto a8
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto i
	}
	eJ = m.G25
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = Fn4540(m, b7, eK)
	a = m.M
	if eL == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b5 + 1
	aR = aQ
	goto ad
a7:
	if b2 <= i {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+16+i<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b4 {
		aR = aP
		goto ad
	}
	b5 = b4
	aQ = aP
	goto ac
ba:
	eO = m.G18
	if j == eO {
		goto ah
	}
	eP = m.G17
	if j == eP {
		goto ah
	}
	eQ = m.G5
	if j != eQ {
		goto bd
	}
ah:
	eR = m.G18
	cm = base.B2i32(j == eR)
be:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto ai
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if cm != 0 {
		i = V
		f = d
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+87)))
	if eT&16 == 0 {
		goto aj
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cp == 0 {
		goto aj
	}
	eV = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	B = eV
bf:
	if B != 0 {
		goto bg
	}
	C = d
	D = ck
	goto j
bd:
	cl = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cl {
		cm = cl
		goto be
	}
	C = d
	D = j
	goto j
aj:
	eW = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	B = eW
	goto bf
bg:
	eX = m.Env.PyDict_SetItem(m, v, d, B)
	a = m.M
	if eX != 0 {
		C = d
		D = B
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		i = V
		f = d
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cr
	if cr != 0 {
		i = V
		f = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = V
	f = d
	goto h
s:
	ak = 355
	al = q
	goto d
aI:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bh
	}
	e0 = m.G22
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cB, e1)
	a = m.M
	if e2 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cC = Fn4521(m, aT)
	a = m.M
	if cC == 0 {
		goto s
	}
	k = cC
	goto J
ak:
	de = 0
	ae = 355
	af = de
	ag = q
	ah = k
	ai = de
	goto G
aJ:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bi
	}
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cF, e6)
	a = m.M
	if e7 == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cG = Fn4521(m, aU)
	a = m.M
	if cG == 0 {
		goto ak
	}
	L = cG
	goto K
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cH + 1
bj:
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cI {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	N = aW
	cL = b + 64
	cM = 3
	Y = aV
	goto aL
am:
	if 1073741823 < a0 {
		goto an
	}
	dd = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	u = dc
	w = q
	goto b
u:
	db = m.G1
	Fn4518(m, db+56651, 356, db+3249)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = fh
	dc = 0
	goto am
aM:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bl
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cV, fd)
	a = m.M
	if fe == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cW = Fn4521(m, aX)
	a = m.M
	if cW == 0 {
		goto u
	}
	s = cW
	goto N
aN:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cX + 1
bm:
	cY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	O = aZ
	aa = aY
	c1 = b + 64
	c2 = 2
	goto aO
aP:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	a0 = da
	dc = r
	goto am
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dC + 1
bo:
	dD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dD + 1
bp:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	P = a5
	aj = a4
	dG = b + 64
	dH = 1
	goto at
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d8, b, bj, d9, ai, bk, aI, bl, aJ, bm, ea, eb, aK, bn, aL, bo int32
	var aj, ec, ed, ee, ef, eg, bp, aM, aN, bq, eh, br, bs, aO, O, P int32
	var ei, ej, ek, el, bt, B, bu, W, X, bv, bw, bx, by, em, en, bz int32
	var bA, ak, bB, eo, bC, Y, bD, d, aP, bE, al, am, h, z, A, ep int32
	var eq, bF, er, aQ, bG, aR, bH, aS, bI, aT, bJ, bK, es, et, eu, aU int32
	var bL, bM, bN, bO, bP, bQ, c, Q, bR, bS, ev, bT, ew, bU, ex, ey int32
	var v, aV, bV, bW, ez, bX, eA, bY, eB, eC, C, bZ, b0, b1, eD, eE int32
	var b2, b3, b4, eF, b5, eG, b6, eH, eI, w, b7, an, eJ, b8, eK, b9 int32
	var eL, eM, R, ca, cb, cc, cd, eN, eO, ce, eP, cf, eQ, eR, x, ao int32
	var eS, cg, eT, ch, eU, eV, i, ci, cj, ck, eW, eX, cl, cm, cn, ap int32
	var eY, co, eZ, aq, ar, aW, as, cp, e, at, Z, D, y, e0, e1, cq int32
	var e2, aX, cr, aY, cs, ct, aZ, a0, cu, cv, e3, e4, e5, cw, cx, cy int32
	var t, cz, cA, S, cB, cC, e6, a1, e7, aa, cD, cE, e8, e9, fa, cF int32
	var j, fb, cG, fc, cH, fd, fe, f, a2, a3, a4, ff, cI, cJ, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, au, fr, av, a5, cK, k, fs int32
	var cL, ft, cM, fu, fv, g, cN, a6, fw, cO, cP, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, aw, cQ, fI, ax, a7, cR, u, a8, fJ, fK int32
	var fL, cS, fM, fN, cT, cU, cV, cW, cX, T, cY, cZ, c0, c1, fO, fP int32
	var a9, ba, c2, c3, c4, c5, U, c6, E, c7, c8, fQ, F, c9, ab, da int32
	var db, dc, dd, de, df, dg, dh, bb, di, dj, dk, ac, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, bc, bd, be, du, dv, dw, dx, dy, dz, dA, dB int32
	var l, n, o, p, q, r, s, ay, az, G, H, I, J, V, aA, aB int32
	var K, L, N, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, bf, bg, bh, bi, dS, aC, ad, ae, af, dT, dU, dV, dW int32
	var dX, dY, aD, dZ, d0, aE, d1, d2, ag, aF, fR, fS, fT, aG, d3, d4 int32
	var aH, d5, d6, d7, ah int32
	var fU int64
	_, _ = ee, fT
	d8 = m.G0
	b = d8 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bj = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d9
	fU = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	if l3 == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto c
	}
	if ai == 0 {
		goto B
	}
	bk = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto C
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 7028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 27635
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, aj+124861, b)
	a = m.M
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
i:
	d7 = m.G1
	Fn5700(m, d7+6992, 231, d7+3818)
	a = m.M
	ah = 0
e:
	m.G0 = b + 112
	return ah
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 7028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 27635
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, aF+124861, b+32)
	a = m.M
	goto c
ap:
	ag = O + 2
	goto b
aq:
	ag = O + 3
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bu + 1
ar:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = m.Env.PySet_New(m, B)
	a = m.M
	if X != 0 {
		goto as
	}
	bv = 0
	bf = B
	bg = bv
	bh = 243
	bi = bv
D:
	dS = m.G1
	Fn5700(m, dS+6992, bh, dS+3818)
	a = m.M
	aC = bf
	ad = bg
	ae = 0
	af = bi
at:
	if ad == 0 {
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dT {
		goto j
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU
	if dU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	if af == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dV {
		goto k
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dW
	if dW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	dX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dX {
		goto E
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dY
	if dY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dZ {
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	if d0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		ah = ae
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d1 {
		ah = ae
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d2
	if d2 != 0 {
		ah = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ah = ae
	goto e
F:
	bp = (2 - l2) & 3
	if bp == 0 {
		aO = l2
		goto au
	}
	aM = l2
	aN = b + 56 + l2<<2
	bq = bp
av:
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eh == 0 {
		ag = aM
		goto b
	}
	br = aM + 1
	bs = bq + -1
	if bs != 0 {
		aM = br
		aN = aN + 4
		bq = bs
		goto av
	}
	aO = br
au:
	if uint32(l2+1) < 3 {
		goto f
	}
	O = aO
	P = b + 56 + aO<<2
aw:
	ei = *(*int32)(unsafe.Add(a, uint32(P)))
	if ei == 0 {
		ag = O
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if ej != 0 {
		goto ax
	}
	ag = O + 1
	goto b
am:
	ef = m.G1
	eg = Fn5903(m, l3, bk, b+80, b+56, l2, ai, ef+7028)
	a = m.M
	if eg < 0 {
		goto c
	}
	goto F
B:
	if l2 != 2 {
		goto ao
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bn + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bo + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto f
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bm + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	ea = m.G1
	eb = Fn5903(m, l3, bk, b+80, b+56, l2, ai, ea+7028)
	a = m.M
	if eb < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto F
an:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto C
ax:
	ek = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if ek == 0 {
		goto ap
	}
	el = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if el == 0 {
		goto aq
	}
	bt = O + 4
	if bt != 2 {
		O = bt
		P = P + 16
		goto aw
	}
	goto f
as:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	em = m.G14
	if by == em {
		goto aC
	}
	en = m.G13
	if by != en {
		goto aD
	}
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bz {
		bA = 0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bz + 1
	bA = 0
aE:
	bD = 0
	d = W
	aP = bA
aF:
	bE = 0
	al = bE
	am = bD
	h = bE
m:
	z = al
	A = am
H:
	if aP != 0 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = m.G14
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ep != eq {
		goto aH
	}
	if bF <= A {
		goto g
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(er+A<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bG < 1073741824 {
		aS = aQ
		bI = bG
		goto I
	}
	aT = aQ
J:
	c = aT
	Q = A + 1
aI:
	if z == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	ev = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[192])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bU == 0 {
		goto aJ
	}
	ex = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	v = ex
aK:
	aV = 245
	bV = 0
	if v != 0 {
		goto aL
	}
	bW = 0
	l = c
	n = bV
	o = bW
	p = d
	q = h
	r = aV
	s = bW
a:
	ay = 0
	az = l
	G = n
	H = o
	I = ay
	J = ay
	V = p
	aA = q
	aB = r
	K = ay
	L = ay
	N = s
o:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto K
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
K:
	if H == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	if N == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dK {
		goto s
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dL
	if dL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto t
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if K == 0 {
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto u
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if L == 0 {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		goto v
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	bf = X
	bg = az
	bh = aB
	bi = aA
	goto D
aD:
	ak = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if ak == 0 {
		bB = 0
		bf = X
		bg = bB
		bh = 244
		bi = bB
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	if bC != 0 {
		bD = -1
		d = ak
		aP = bC
		goto aF
	}
	Y = 0
	l = Y
	n = Y
	o = Y
	p = ak
	q = Y
	r = 244
	s = Y
	goto a
L:
	l = c
	n = 0
	o = dz
	p = d
	q = dA
	r = dB
	s = an
	goto a
M:
	dz = 0
	dA = h
	dB = dy
	goto L
N:
	l = c
	n = dw
	o = 0
	p = d
	q = h
	r = dx
	s = an
	goto a
O:
	dz = du
	dA = dv
	dB = ao
	goto L
aM:
	cC = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[193])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[194])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a1, e7)
	a = m.M
	if aa == 0 {
		goto aN
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cD {
		j = aa
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD + 1
	j = aa
P:
	fb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[195])))
	fc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if cH == 0 {
		goto aO
	}
	fd = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	f = fd
aP:
	a2 = 252
	if f != 0 {
		goto aQ
	}
	a3 = 0
	bc = a3
	bd = a3
	be = a3
Q:
	az = c
	G = S
	H = e
	I = 0
	J = j
	V = d
	aA = t
	aB = a2
	K = bc
	L = bd
	N = be
	goto o
aR:
	eO = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[192])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cf == 0 {
		goto aS
	}
	eQ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	x = eQ
aT:
	ao = 249
	if x == 0 {
		dy = ao
		goto M
	}
	eS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[196])))
	eT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if ch == 0 {
		goto aU
	}
	eU = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, x, cg)
	a = m.M
	i = eU
aV:
	if i == 0 {
		du = x
		dv = h
		goto O
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eW = m.G14
	if ck == eW {
		goto aW
	}
	eX = m.G13
	if ck != eX {
		goto aX
	}
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if cl <= 1073741823 {
		goto aY
	}
	e = i
	at = 0
	Z = 0
w:
	D = at
	y = h
aZ:
	if Z != 0 {
		goto a0
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e1 = m.G14
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e0 != e1 {
		goto a1
	}
	if cq <= D {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e2+D<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cr < 1073741824 {
		ct = cr
		aZ = aX
		goto S
	}
	a0 = aX
T:
	cy = D + 1
	t = a0
a2:
	if y == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	S = 0
	cB = m.Env.PySequence_Contains(m, X, t)
	a = m.M
	if S <= cB {
		goto a3
	}
	l = c
	n = S
	o = e
	p = d
	q = t
	r = 250
	s = 0
	goto a
g:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		bQ = bN
		goto a4
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	bQ = bP
a4:
	aC = X
	ad = z
	ae = bQ
	af = h
	goto at
aG:
	bJ = m.T0[aP].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bJ != 0 {
		c = bJ
		Q = A
		goto aI
	}
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto g
	}
	es = m.G25
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = Fn5724(m, bK, et)
	a = m.M
	if eu != 0 {
		goto a5
	}
	aU = 0
	l = z
	n = aU
	o = aU
	p = d
	q = h
	r = 244
	s = aU
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bI + 1
	aT = aS
	goto J
aH:
	if bF <= A {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bH {
		aT = aR
		goto J
	}
	aS = aR
	bI = bH
	goto I
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aJ:
	ey = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	v = ey
	goto aK
aL:
	ez = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[196])))
	eA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bY == 0 {
		goto a6
	}
	eB = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, v, bX)
	a = m.M
	C = eB
a7:
	if C != 0 {
		goto a8
	}
	l = c
	n = bV
	o = v
	p = d
	q = h
	r = aV
	s = 0
	goto a
a6:
	eC = m.Env.PyObject_GetAttr(m, v, bX)
	a = m.M
	C = eC
	goto a7
a8:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	b1 = 0
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[197])))
	b2 = m.Env.PySequence_Contains(m, C, eE)
	a = m.M
	if !(b1 <= b2) {
		l = c
		n = C
		o = b1
		p = d
		q = h
		r = aV
		s = 0
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	if b2 == 1 {
		z = c
		A = Q
		goto H
	}
	eF = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[192])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if b6 == 0 {
		goto a9
	}
	eH = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	w = eH
ba:
	b7 = 247
	an = 0
	if w == an {
		dy = b7
		goto M
	}
	eJ = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[198])))
	eK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if b9 == 0 {
		goto bb
	}
	eL = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, w, b8)
	a = m.M
	R = eL
bc:
	if R == 0 {
		dw = w
		dx = b7
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto Y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	eN = m.G17
	if R == eN {
		z = c
		A = Q
		goto H
	}
	goto aR
a9:
	eI = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	w = eI
	goto ba
bb:
	eM = m.Env.PyObject_GetAttr(m, w, b8)
	a = m.M
	R = eM
	goto bc
aS:
	eR = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	x = eR
	goto aT
aU:
	eV = m.Env.PyObject_GetAttr(m, x, cg)
	a = m.M
	i = eV
	goto aV
Z:
	if 1073741823 < aW {
		e = aq
		at = ar
		Z = as
		goto w
	}
	cp = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	if cp != 0 {
		e = aq
		at = ar
		Z = as
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = aq
	at = ar
	Z = as
	goto w
aX:
	ap = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if ap == 0 {
		dw = i
		dx = ao
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eY)+112))
	if co != 0 {
		goto bd
	}
	l = c
	n = i
	o = ap
	p = d
	q = h
	r = ao
	s = an
	goto a
aY:
	cm = cl + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	cn = 0
	aq = i
	ar = cn
	aW = cm
	as = cn
	goto Z
bd:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = ap
	ar = -1
	aW = eZ
	as = co
	goto Z
h:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		al = c
		am = Q
		h = y
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		al = c
		am = Q
		h = y
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = c
	am = Q
	h = y
	goto m
a0:
	cu = m.T0[Z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cu != 0 {
		cy = D
		t = cu
		goto a2
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto h
	}
	e3 = m.G25
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = Fn5724(m, cv, e4)
	a = m.M
	if e5 == 0 {
		du = e
		dv = y
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ct + 1
	a0 = aZ
	goto T
a1:
	if cq <= D {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e+16+D<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cs {
		a0 = aY
		goto T
	}
	ct = cs
	aZ = aY
	goto S
a3:
	if cB != 0 {
		D = cy
		y = t
		goto aZ
	}
	goto aM
aa:
	l = c
	n = S
	o = e
	p = d
	q = t
	r = 251
	s = 0
	goto a
aN:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto be
	}
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cE, e9)
	a = m.M
	if fa == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cF = Fn5703(m, a1)
	a = m.M
	if cF == 0 {
		goto aa
	}
	j = cF
	goto P
aO:
	fe = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	f = fe
	goto aP
aQ:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ff = m.G27
	if a4 != ff {
		goto bf
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if cI <= 1073741823 {
		goto bg
	}
	k = f
y:
	fs = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[199])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cM == 0 {
		goto bh
	}
	fu = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	g = fu
bi:
	if g != 0 {
		goto bj
	}
	cN = 0
	bc = k
	bd = cN
	be = cN
	goto Q
ab:
	dt = 0
	az = c
	G = do
	H = e
	I = dp
	J = dq
	V = d
	aA = t
	aB = dr
	K = dt
	L = dt
	N = ds
	goto o
ac:
	if 1073741823 < a5 {
		k = av
		goto y
	}
	cK = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		k = av
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = av
	goto y
bf:
	fg = m.G26
	if a4 != fg {
		goto bk
	}
	fh = m.G26
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+44))
	fj = m.T0[fi].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	au = fj
ad:
	if au != 0 {
		goto bl
	}
	do = S
	dp = f
	dq = j
	dr = a2
	ds = 0
	goto ab
bg:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	av = f
	a5 = cJ
	goto ac
bk:
	fk = m.G10
	if a4 == fk {
		fl = m.G10
		fm = *(*int32)(unsafe.Add(a, uint32(fl)+44))
		fn = m.T0[fm].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		au = fn
		goto ad
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[200])))
	fq = m.Env.PyObject_Format(m, f, fp)
	a = m.M
	au = fq
	goto ad
bl:
	fr = *(*int32)(unsafe.Add(a, uint32(f)))
	av = au
	a5 = fr
	goto ac
bh:
	fv = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	g = fv
	goto bi
bj:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fw = m.G27
	if a6 != fw {
		goto bm
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO <= 1073741823 {
		goto bn
	}
	u = g
z:
	a8 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	fM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cU = 25
	cV = 31
	cW = 2
	cX = 7
	T = Fn5912(m, b+80, 5, fM+fN+122, cT<<(uint(cU)%32)>>(uint(cV)%32)+int32(uint32(cT)>>(uint(cW)%32))&cX|(cS<<(uint(cU)%32)>>(uint(cV)%32)+int32(uint32(cS)>>(uint(cW)%32))&cX))
	a = m.M
	if T != 0 {
		goto bo
	}
	bc = k
	bd = u
	be = 0
	goto Q
ae:
	if 1073741823 < a7 {
		u = ax
		goto z
	}
	cR = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		u = ax
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = ax
	goto z
bm:
	fx = m.G26
	if a6 != fx {
		goto bp
	}
	fy = m.G26
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
	fA = m.T0[fz].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aw = fA
af:
	if aw != 0 {
		goto bq
	}
	cQ = 0
	az = c
	G = S
	H = e
	I = g
	J = j
	V = d
	aA = t
	aB = a2
	K = k
	L = cQ
	N = cQ
	goto o
bn:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	ax = g
	a7 = cP
	goto ae
bp:
	fB = m.G10
	if a6 == fB {
		fC = m.G10
		fD = *(*int32)(unsafe.Add(a, uint32(fC)+44))
		fE = m.T0[fD].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aw = fE
		goto af
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[200])))
	fH = m.Env.PyObject_Format(m, g, fG)
	a = m.M
	aw = fH
	goto af
bq:
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = aw
	a7 = fI
	goto ae
bo:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto ag
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	if cZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto ah
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	fO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fP = m.G12
	if fO == fP {
		goto br
	}
	U = j
	c6 = -2147483647
	E = 0
	c7 = b + 72
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	c8 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	F = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[205])))
	if F == 0 {
		di = T
		dj = U
		dk = E
		goto bt
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
bu:
	ab = m.Env.PyObject_Vectorcall(m, U, c7, c6, F)
	a = m.M
	if E == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto A
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	dc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	if ab != 0 {
		goto bv
	}
	bb = 0
	di = bb
	dj = bb
	dk = bb
bt:
	do = 0
	dp = di
	dq = dj
	dr = 251
	ds = dk
	goto ab
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c2 + 1
bw:
	c3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c3 + 1
bx:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	U = a9
	c6 = 2
	E = ba
	c7 = b + 68
	goto bs
bv:
	ac = 0
	Fn5735(m, ab, ac, ac, ac)
	a = m.M
	dl = 251
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		goto by
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dn
	if dn == 0 {
		m.Env.X_Py_Dealloc(m, ab)
		a = m.M
		l = c
		n = ac
		o = e
		p = d
		q = t
		r = dl
		s = 0
		goto a
	}
by:
	l = c
	n = ac
	o = e
	p = d
	q = t
	r = dl
	s = 0
	goto a
}
func Fn6996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, eC, b, eD, aX, aY, bt, eE, bu, eF, B, aj, eG, eH, eI, ak int32
	var bv, L, bw, al, bx, eJ, by, bz, N, eK, am, eL, eM, eN, bA, bB int32
	var aZ, eO, bC, bD, bE, bF, bG, bH, c, bI, bJ, eP, a0, eQ, O, bK int32
	var bL, eR, eS, eT, bM, l, bN, eU, a1, eV, P, bO, bP, eW, eX, eY int32
	var bQ, q, bR, bS, bT, bU, eZ, e0, e1, e2, e3, e4, e5, y, bV, bW int32
	var bX, bY, e6, bZ, a2, e7, b0, e8, e9, J, an, fa, fb, a3, a4, b1 int32
	var b2, b3, b4, b5, Q, K, b6, e, b7, b8, b9, ca, cb, cc, cd, ce int32
	var ao, fc, fd, fe, ff, cf, cg, C, ch, fg, fh, ci, cj, ck, cl, fi int32
	var cm, a5, fj, cn, fk, fl, n, co, cp, cq, fm, fn, ap, cr, a6, cs int32
	var ct, cu, cv, cw, f, cx, aq, cy, fo, cz, cA, D, fp, fq, cB, cC int32
	var cD, cE, z, cF, cG, fr, R, fs, ft, fu, fv, fw, j, cH, cI, r int32
	var S, ar, cJ, cK, cL, cM, fx, fy, cN, cO, cP, cQ, cR, as, cS, cT int32
	var cU, cV, cW, cX, fz, cY, cZ, c0, c1, c2, c3, c4, c5, c6, a7, o int32
	var at, c7, s, h, i, fA, fB, c8, fC, a8, c9, a9, da, db, ba, bb int32
	var dc, dd, fD, fE, fF, de, df, dg, dh, di, dj, dk, d, au, dl, fG int32
	var fH, dm, dn, av, do, fI, dp, bc, dq, dr, T, fJ, fK, fL, fM, bd int32
	var ds, dt, fN, fO, fP, aw, du, be, dv, dw, bf, dx, U, V, dy, dz int32
	var k, dA, dB, fQ, bg, A, W, dC, fR, fS, dD, dE, dF, dG, dH, p int32
	var g, dI, dJ, dK, dL, fT, E, dM, dN, fU, fV, dO, dP, dQ, dR, ax int32
	var t, dS, fW, bh, fX, fY, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, fZ, d4, d5, f0, f1, f2, bi, bj, d6, ay, d7, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, d8, d9, aJ, aK, F, aL, aM, ea, eb, bk int32
	var bl, bm, bn, aN, bo, bp, bq, X, ec, ed, ee, ef, br, eg, eh, ei int32
	var ej, ek, Y, Z, aa, ab, ac, ad, ae, el, em, G, aO, aP, H, aQ int32
	var I, en, eo, ep, eq, er, es, aR, aS, aT, u, v, w, x, et, af int32
	var ag, aU, ah, eu, ev, ew, ex, ey, ez, aV, eA, eB, ai int32
	var f3, aW int64
	_, _, _, _, _, _, _ = eI, eK, eN, fp, fM, fP, f2
	bs = 0
	eC = m.G0
	b = eC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	eD = m.G1
	f3 = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f3
	if l3 == bs {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto b
	}
	if aX == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 125320
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, am+124861, b+48)
	a = m.M
b:
	bH = m.G1
	Fn6885(m, bH+96639, 37, bH+2570)
	a = m.M
	ai = 0
c:
	m.G0 = b + 128
	return ai
F:
	if ag == 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eu {
		goto i
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ev
	if ev != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	if af == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ew {
		goto j
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ex
	if ex != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		goto G
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ez
	if ez != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
G:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aV == 0 {
		ai = ah
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		ai = ah
		goto c
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eB
	if eB != 0 {
		ai = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ai = ah
	goto c
a:
	et = m.G1
	Fn6885(m, et+96639, w, et+2570)
	a = m.M
	af = u
	ag = v
	aU = x
	ah = 0
	goto F
d:
	u = aR
	v = 0
	w = aS
	x = aT
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
as:
	bJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[207])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[208])))
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eP, a0, eQ)
	a = m.M
	if O == 0 {
		goto at
	}
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		l = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bK + 1
	l = O
I:
	bN = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[207])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[209])))
	eV = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eU, a1, eV)
	a = m.M
	if P == 0 {
		goto au
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		q = P
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bO + 1
	q = P
J:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto K
	}
	eZ = m.G27
	e0 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, q, eZ)
	a = m.M
	y = e0
L:
	bV = 44
	if y != 0 {
		goto av
	}
	bW = 0
	eg = bW
	eh = bV
	ei = q
	ej = bW
aw:
	ek = 0
	Y = ek
	Z = eg
	aa = l
	ab = eh
	ac = ei
	ad = ej
	ae = ek
M:
	el = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < el {
		G = Y
		aO = Z
		aP = ab
		H = ac
		aQ = ad
		I = ae
		goto k
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = em
	if em != 0 {
		G = Y
		aO = Z
		aP = ab
		H = ac
		aQ = ad
		I = ae
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	G = Y
	aO = Z
	aP = ab
	H = ac
	aQ = ad
	I = ae
k:
	if H == 0 {
		goto l
	}
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto l
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto m
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eq
	if eq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	u = aQ
	v = aO
	w = aP
	x = c
	goto a
N:
	aZ = 0
	eO = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bC = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, al, aZ)
	a = m.M
	if bC != 0 {
		c = bC
		goto H
	}
	bD = 37
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		aR = aZ
		aS = bD
		aT = bE
		goto d
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	aR = aZ
	aS = bD
	aT = bG
	goto d
ax:
	if B == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
o:
	bw = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[210])))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[211])))
	if bx < 1 {
		goto N
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if eJ != 12 {
		goto N
	}
	by = m.G1
	bz = bx + -1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[211]))) = bz
	N = *(*int32)(unsafe.Add(a, uint32(by+1014404+bz<<2)+756))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	eK = m.Env.PyObject_Init(m, N, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	c = N
	goto H
D:
	if l2 != 1 {
		goto ar
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	L = ak
	goto o
E:
	eE = m.G1
	bu = 0
	eF = Fn6991(m, l3, l1+l2<<2, b+112, b+108, l2, aX, eE+96723, bu)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eF < bu {
		goto ax
	}
	if l2 != 0 {
		L = B
		goto o
	}
	if B != 0 {
		L = B
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 125320
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aj+124861, b+80)
	a = m.M
	goto b
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	goto E
O:
	aR = 0
	aS = 44
	aT = c
	goto d
at:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aA
	}
	eR = m.G22
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, bL, eS)
	a = m.M
	if eT == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bM = Fn6888(m, a0)
	a = m.M
	if bM == 0 {
		goto O
	}
	l = bM
	goto I
P:
	br = 0
	eg = br
	eh = 44
	ei = br
	ej = br
	goto aw
au:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aB
	}
	eW = m.G22
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, bP, eX)
	a = m.M
	if eY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bQ = Fn6888(m, a1)
	a = m.M
	if bQ == 0 {
		goto P
	}
	q = bQ
	goto J
K:
	if bS == 0 {
		goto aC
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if e1 != 0 {
		e2 = m.G27
		e3 = Fn6889(m, q, e2)
		a = m.M
		y = e3
		goto L
	}
aC:
	e4 = m.G27
	e5 = Fn6890(m, q, e4)
	a = m.M
	y = e5
	goto L
av:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	e6 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[212])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b0 == 0 {
		goto aD
	}
	e8 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, a2, bZ)
	a = m.M
	J = e8
aE:
	if J != 0 {
		goto aF
	}
	an = 0
	Y = y
	Z = an
	aa = l
	ab = bV
	ac = an
	ad = an
	ae = an
	goto M
aD:
	e9 = m.Env.PyObject_GetAttr(m, a2, bZ)
	a = m.M
	J = e9
	goto aE
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fb = m.G12
	if fa == fb {
		goto aG
	}
	b5 = b + 116
	Q = l
	K = 0
	b6 = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	e = Fn6891(m, Q, b5, b6)
	a = m.M
	if K == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	cd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	ao = 0
	if e != 0 {
		goto aI
	}
	aR = ao
	aS = 44
	aT = c
	goto d
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b1 + 1
aJ:
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b2 + 1
aK:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	b5 = b + 112
	Q = a3
	K = a4
	b6 = 3
	goto aH
aI:
	fc = m.G18
	if e == fc {
		goto V
	}
	fd = m.G17
	if e == fd {
		goto V
	}
	fe = m.G5
	if e != fe {
		goto aL
	}
V:
	ff = m.G18
	cg = base.B2i32(e == ff)
aM:
	if cg == 0 {
		goto aN
	}
	f = e
e:
	cx = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[213])))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[214])))
	if cy < 1 {
		goto W
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fo != 32 {
		goto W
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[214]))) = cA
	D = *(*int32)(unsafe.Add(a, uint32(cz+1014404+cA<<2)+792))
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(D))) = aW
	fp = m.Env.PyObject_Init(m, D, aq)
	a = m.M
	m.Env.PyObject_GC_Track(m, D)
	a = m.M
	z = D
aO:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cG + 1
aQ:
	fr = m.G2
	R = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[215])))
	ft = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[216])))
	fu = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[217])))
	fv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[218])))
	fw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[219])))
	j = Fn6998(m, fs, fr+3749, ft, z, fu, fv, fw)
	a = m.M
	if j == 0 {
		S = z
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto X
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	r = m.Env.PyList_New(m, int32(0))
	a = m.M
	if r != 0 {
		goto aR
	}
	u = j
	v = f
	w = 48
	x = c
	goto a
aL:
	cf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto aM
	}
	u = 0
	v = e
	w = 45
	x = c
	goto a
Y:
	ec = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ec {
		goto Z
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed
	if ed != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Z:
	if X == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	if bm == 0 {
		G = bk
		aO = bl
		aP = bn
		H = bo
		aQ = bp
		I = bq
		goto k
	}
	Y = bk
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = bq
	goto M
s:
	c7 = 0
	s = a7
	h = c7
	i = c7
t:
	if at != 0 {
		goto aS
	}
	fA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fB = m.G14
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fA != fB {
		goto aT
	}
	if c8 <= s {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fC+s<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if c9 < 1073741824 {
		db = c9
		ba = a8
		goto aa
	}
	bb = a8
ab:
	d = bb
	au = s + 1
aU:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fG = m.G13
	if dl == fG {
		goto aV
	}
	fH = m.G14
	if dl != fH {
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm != 2 {
		T = dm
		goto ac
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < do {
		dp = dn
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = do + 1
	fI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = fI
aX:
	bc = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dq <= 1073741823 {
		dw = av
		bf = bc
		dx = dq
		goto ad
	}
	U = av
	V = bc
ae:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		p = U
		g = V
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	if dz == 0 {
		dF = U
		dG = V
		dH = d
		goto af
	}
	p = U
	g = V
g:
	if i == 0 {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dI {
		goto u
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dJ
	if dJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		goto v
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dL
	if dL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	fT = m.G5
	if g == fT {
		s = au
		h = g
		i = p
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == E {
		goto aY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		ax = g
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dM + 1
	ax = g
ag:
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t != 0 {
		goto aZ
	}
	dV = ax
	dW = 0
a0:
	dX = dV
	dY = dW
a1:
	dZ = 0
	aD = dZ
	aE = dX
	aF = g
	aG = p
	aH = dZ
	aI = dY
a2:
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		aJ = aD
		aK = aE
		F = aF
		aL = aH
		aM = aI
		goto w
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d9
	if d9 != 0 {
		aJ = aD
		aK = aE
		F = aF
		aL = aH
		aM = aI
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	aJ = aD
	aK = aE
	F = aF
	aL = aH
	aM = aI
w:
	if F == 0 {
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
	bk = aJ
	bl = f
	bm = aK
	bn = 48
	aN = r
	bo = o
	bp = j
	bq = aL
	X = aM
	goto Y
ah:
	c6 = 0
	bk = c6
	bl = cZ
	bm = c0
	bn = c1
	aN = c2
	bo = c3
	bp = c4
	bq = c6
	X = c5
	goto Y
a3:
	fz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	if cY != 0 {
		a7 = -1
		o = as
		at = cY
		goto s
	}
	cZ = f
	c0 = 0
	c1 = cQ
	c2 = r
	c3 = as
	c4 = j
	c5 = cR
	goto ah
ai:
	cX = 0
	cZ = cS
	c0 = cX
	c1 = cT
	c2 = cU
	c3 = cX
	c4 = cV
	c5 = cW
	goto ah
aN:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ch + 1
a4:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[220])))
	ci = m.Env.PyObject_HasAttrWithError(m, C, fh)
	a = m.M
	if ci == -1 {
		cj = 0
		cS = e
		cT = 45
		cU = C
		cV = cj
		cW = cj
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		goto aj
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	if ci == 0 {
		f = e
		goto e
	}
	fi = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[220])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cn == 0 {
		goto a5
	}
	fk = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, a5, cm)
	a = m.M
	n = fk
a6:
	co = 46
	if n != 0 {
		goto a7
	}
	u = 0
	v = e
	w = co
	x = c
	goto a
a5:
	fl = m.Env.PyObject_GetAttr(m, a5, cm)
	a = m.M
	n = fl
	goto a6
a7:
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cp + 1
a8:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	ap = m.Env.PyObject_VectorcallMethod(m, fn, b+112, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto y
	}
	a6 = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		ct = a6
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs
a9:
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if ap == 0 {
		u = 0
		v = e
		w = co
		x = c
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		f = ap
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		f = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = ap
	goto e
aR:
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fx = m.G14
	if cM == fx {
		goto ba
	}
	fy = m.G13
	if cM != fy {
		goto bb
	}
ba:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		a7 = cN
		o = j
		at = cN
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cO + 1
	cP = 0
	a7 = cP
	o = j
	at = cP
	goto s
q:
	ar = 47
	cJ = m.G1
	Fn6885(m, cJ+35439, ar, cJ+2570)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if cK <= 1073741823 {
		goto bc
	}
	u = ao
	v = f
	w = ar
	x = c
	goto a
W:
	fq = *(*int32)(unsafe.Add(a, uint32(aq)+152))
	cB = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, aq, 0)
	a = m.M
	if cB != 0 {
		z = cB
		goto aO
	}
	cC = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		S = cC
		goto q
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = cD + 1
	S = cE
	goto q
bc:
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		u = ao
		v = f
		w = ar
		x = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	u = ao
	v = f
	w = ar
	x = c
	goto a
bb:
	cQ = 48
	cR = 0
	as = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if as != 0 {
		goto a3
	}
	cS = f
	cT = cQ
	cU = r
	cV = j
	cW = cR
	goto ai
z:
	if i == 0 {
		aJ = az
		aK = aA
		F = h
		aL = aB
		aM = aC
		goto w
	}
	aD = az
	aE = aA
	aF = h
	aG = i
	aH = aB
	aI = aC
	goto a2
h:
	d7 = 0
	az = d7
	aA = d
	aB = ay
	aC = d7
	goto z
A:
	d6 = 0
	az = bi
	aA = d6
	aB = bj
	aC = d6
	goto z
ak:
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto al
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d2
	if d2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	d3 = 0
	fZ = Fn7000(m)
	a = m.M
	if fZ != 0 {
		bi = A
		bj = d3
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0
	d4 = m.G1
	if A != 0 {
		goto bd
	}
	d5 = 27635
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4 + d5
	f0 = m.G9
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, d4+53039, b+32)
	a = m.M
	bi = A
	bj = d3
	goto A
bf:
	dV = 0
	dW = t
	goto a0
f:
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	if i == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto C
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dk
	if dk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	af = j
	ag = f
	aU = c
	ah = r
	goto F
aS:
	dc = m.T0[at].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if dc != 0 {
		d = dc
		au = s
		goto aU
	}
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto f
	}
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = Fn6911(m, dd, fE)
	a = m.M
	if fF != 0 {
		goto bg
	}
	de = 0
	bi = de
	bj = de
	goto A
aa:
	*(*int32)(unsafe.Add(a, uint32(ba))) = db + 1
	bb = ba
	goto ab
aT:
	if c8 <= s {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o+16+s<<2)))
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < da {
		bb = a9
		goto ab
	}
	db = da
	ba = a9
	goto aa
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
af:
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	p = dF
	g = dG
	goto g
aW:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bh
	}
	ay = 0
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(bf))) = dx + 1
	U = dw
	V = bf
	goto ae
bi:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = du + 1
bj:
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= dv {
		U = aw
		V = be
		goto ae
	}
	dw = aw
	bf = be
	dx = dv
	goto ad
ac:
	if T < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fJ = m.G1
	fK = m.G9
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+124945, b)
	a = m.M
	ay = 0
	goto h
aV:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dr == 2 {
		goto bi
	}
	T = dr
	goto ac
bk:
	bd = 0
	if T < bd {
		ay = bd
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	ds = m.G1
	if T != 0 {
		goto bl
	}
	dt = 27635
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds + dt
	fN = m.G9
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ds+53039, b+16)
	a = m.M
	ay = bd
	goto h
bl:
	dt = 125320
	goto bm
bh:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fQ)+112))
	A = m.T0[bg].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if A == 0 {
		d0 = 0
		goto ak
	}
	W = m.T0[bg].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if W == 0 {
		d0 = 1
		goto ak
	}
	dC = 0
	fR = m.T0[bg].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fS = Fn6999(m, fR)
	a = m.M
	if !(dC <= fS) {
		az = A
		aA = dC
		aB = k
		aC = W
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		p = A
		g = W
		goto g
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		p = A
		g = W
		goto g
	}
	dF = A
	dG = W
	dH = k
	goto af
aY:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	dO = m.Env.PyObject_VectorcallMethod(m, fV, b+112, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	if dO != 0 {
		ax = dO
		goto ag
	}
	dR = 0
	dX = dR
	dY = dR
	goto a1
aZ:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dS + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = p
	fW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(fW <= bh) {
		*(*int32)(unsafe.Add(a, uint32(r)+8)) = bh + 1
		fX = *(*int32)(unsafe.Add(a, uint32(r)+12))
		*(*int32)(unsafe.Add(a, uint32(fX+bh<<2))) = t
		s = au
		h = g
		i = p
		goto t
	}
	fY = m.Env.PyList_Append(m, r, t)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	if fY == 0 {
		s = au
		h = g
		i = p
		goto t
	}
	goto bf
bd:
	d5 = 125320
	goto be
}
func Fn7625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, a4, c7, X, a5, av, a6, aw, a7, c8, c9, ax, a8, ay, a9 int32
	var Y, da, db, dc, dd, de, ba, az, aA, bb, df, bc, bd, aB, z, A int32
	var dg, dh, di, dj, be, d, c, aC, bf, I, dk, aD, u, dl, bg, aE int32
	var bh, aF, bi, dm, aG, j, k, J, dn, bj, do, dp, aH, dq, bk, l int32
	var dr, ds, dt, du, dv, Z, bl, bm, dw, bn, dx, K, aI, bo, aJ, bp int32
	var bq, br, bs, L, bt, aK, aL, aM, dy, dz, aN, bu, dA, aO, dB, bv int32
	var n, dC, dD, dE, dF, dG, aa, bw, bx, dH, dI, dJ, by, dK, dL, bz int32
	var dM, ab, aP, ac, dN, dO, aQ, bA, dP, ad, bB, dQ, dR, dS, bC, dT int32
	var dU, dV, dW, o, dX, dY, dZ, d0, d1, ae, bD, bE, aR, aS, r, d2 int32
	var d3, N, bF, af, B, bG, d4, aT, d5, O, bH, bI, d6, d7, d8, bJ int32
	var f, h, bK, d9, aU, ea, P, bL, bM, eb, ec, ed, bN, p, ee, ef int32
	var aV, aW, bO, bP, bQ, bR, Q, bS, C, bT, v, bU, bV, bW, bX, eg int32
	var eh, ei, ag, bY, ej, ek, ah, aX, bZ, b0, b1, b2, b3, D, R, b4 int32
	var el, em, E, b5, b6, b7, b8, b9, ca, ai, aY, cb, cc, g, cd, ce int32
	var cf, cg, ch, aj, ci, cj, q, w, ck, en, x, s, eo, cl, ep, eq int32
	var er, es, et, aZ, cm, cn, a0, eu, co, a1, cp, ev, ew, a2, cq, a3 int32
	var ex, cr, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, ak, y, S int32
	var eJ, eK, T, cs, ct, cu, eL, eM, U, cv, cw, F, cx, cy, i, e int32
	var cz, al, cA, cB, cC, cD, cE, cF, am, cG, cH, an, cI, cJ, ao, cK int32
	var cL, cM, cN, cO, cP, cQ, ap, cR, cS, cT, cU, cV, cW, t, aq, cX int32
	var cY, ar, cZ, c0, V, as, eN, eO, eP, at, c1, c2, au, c3, c4, c5 int32
	var W int32
	var eQ int64
	var eR, eS, G, H float64
	_, _ = dc, eP
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	eQ = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eQ
	if l3 == 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto j
	}
	if X == 0 {
		goto H
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto I
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 37713
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27635
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Y+124861, b)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto r
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	c5 = m.G1
	Fn7487(m, c5+37682, 285, c5+1676)
	a = m.M
	W = 0
l:
	m.G0 = b + 96
	return W
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 37713
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 27635
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, as+124861, b+32)
	a = m.M
	goto j
ah:
	V = z + 2
	goto i
ai:
	V = z + 3
	goto i
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	bf = b + 76
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aD = dk
aj:
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	if u == 0 {
		goto ak
	}
	dl = m.G5
	if u != dl {
		goto al
	}
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bg != 0 {
		aD = bg
		goto aj
	}
	aE = 0
	aG = aE
	j = aE
	k = aE
am:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G10
	if J != dn {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = m.G10
	if bj != do {
		goto ao
	}
	eR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(eR, eS) != 0 {
		goto b
	}
a:
	bG = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[225])))
	aT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[226])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aT, d5)
	a = m.M
	if O == 0 {
		goto ap
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		f = O
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bH + 1
	f = O
J:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto e
	}
	bK = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[225])))
	aU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[227])))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aU, ea)
	a = m.M
	if P == 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		p = P
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bL + 1
	p = P
K:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = m.G12
	if ee == ef {
		goto ar
	}
	Q = p
	bS = bf
	C = 0
	bT = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	v = Fn7484(m, Q, bS, bT)
	a = m.M
	if C == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	if v == 0 {
		goto e
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[228])))
	ei = m.Env.PyDict_SetItem(m, h, eh, v)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ei < 0 {
		goto at
	}
	if 1073741823 < ag {
		goto M
	}
	bY = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G12
	if ej == ek {
		goto au
	}
	b3 = -2147483646
	D = 0
	R = f
	b4 = bf
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = em
	E = Fn7484(m, R, b4, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	if D == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	ai = 288
	if E == 0 {
		g = ai
		goto c
	}
	aY = 0
	Fn7520(m, E, aY, aY, aY)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		g = ai
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		g = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = ai
c:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	q = g
n:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ck = *(*int32)(unsafe.Add(a, uint32(I)+88))
	en = m.G15
	if ck == w {
		i = q
		e = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	s = *(*int32)(unsafe.Add(a, uint32(en)))
	if x == s {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eo)+84))
	if cl&67108864 == 0 {
		goto aw
	}
	ep = Fn7585(m, x, s)
	a = m.M
	a2 = ep
P:
	if a2 == 0 {
		i = q
		e = w
		goto d
	}
u:
	cq = m.G1
	Fn7487(m, cq+37682, q, cq+1676)
	a = m.M
	Fn7586(m, I, b+92, b+88, b+84)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G27
	if a3 != ex {
		goto ax
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		y = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
	y = c
Q:
	S = 291
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[230])))
	T = m.Env.PyUnicode_Concat(m, eK, y)
	a = m.M
	if T != 0 {
		goto ay
	}
	i = S
	e = y
d:
	cz = *(*int32)(unsafe.Add(a, uint32(I)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aG
	if al == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cK {
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cL
	if cL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cO = m.G1
	Fn7487(m, cO+37682, i, cO+1676)
	a = m.M
	t = 0
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto C
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto C
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		W = t
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		W = t
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		W = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	W = t
	goto l
R:
	ba = (2 - l2) & 3
	if ba == 0 {
		aB = l2
		goto az
	}
	az = l2
	aA = b + 64 + l2<<2
	bb = ba
aA:
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if df == 0 {
		V = az
		goto i
	}
	bc = az + 1
	bd = bb + -1
	if bd != 0 {
		az = bc
		aA = aA + 4
		bb = bd
		goto aA
	}
	aB = bc
az:
	if uint32(l2+1) < 3 {
		goto m
	}
	z = aB
	A = b + 64 + aB<<2
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if dg == 0 {
		V = z
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dh != 0 {
		goto aC
	}
	V = z + 1
	goto i
ae:
	dd = m.G1
	de = Fn7579(m, l3, a5, b+72, b+64, l2, X, dd+37713)
	a = m.M
	if de < 0 {
		goto j
	}
	goto R
H:
	if l2 != 2 {
		goto ag
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto m
I:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a7 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	c8 = m.G1
	c9 = Fn7579(m, l3, a5, b+72, b+64, l2, X, c8+37713)
	a = m.M
	if c9 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto R
af:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a6 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a6 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	goto I
aC:
	di = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if di == 0 {
		goto ah
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dj == 0 {
		goto ai
	}
	be = z + 4
	if be != 2 {
		z = be
		A = A + 16
		goto aB
	}
	goto m
al:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi + 1
aI:
	dm = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aG = u
	j = aF
	k = dm
	goto am
b:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
aJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aG
	if ap == 0 {
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		t = c
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		t = c
		goto o
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		t = c
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = c
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	aj = 288
	if h == ch {
		q = aj
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		q = aj
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		q = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = aj
	goto n
at:
	if 1073741823 < ag {
		goto e
	}
	ce = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
g:
	if B != 0 {
		goto b
	}
	goto a
p:
	B = int32(uint32(af) >> 31)
	goto g
F:
	if N == 0 {
		goto a
	}
	if K&2 != 0 {
		goto aK
	}
	bF = N
aL:
	af = bF
	goto p
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = d2 - d3
	goto F
T:
	B = int32(uint32(by) >> 31)
	goto g
f:
	if 0 <= r {
		B = r
		goto g
	}
	g = 287
	goto c
G:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	r = aS
	goto f
h:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(0))
	a = m.M
	if o != 0 {
		goto aN
	}
	g = 287
	goto c
an:
	dw = m.G26
	if J != dw {
		goto aO
	}
	if c == d {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G26
	if bn != dx {
		goto aP
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != aI {
		goto aQ
	}
	L = int32(uint32(K) >> 3)
aR:
	if L == 0 {
		goto a
	}
	if L == 1 {
		goto aM
	}
	bt = L<<2 + 8
	aK = L
	aL = c + bt
	aM = d + bt
aS:
	dy = *(*int32)(unsafe.Add(a, uint32(aL)))
	dz = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dy - dz
	if uint32(aK) < 2 {
		N = aN
		goto F
	}
	bu = -4
	if aN == 0 {
		aK = aK + -1
		aL = aL + bu
		aM = aM + bu
		goto aS
	}
	N = aN
	goto F
ao:
	dp = m.G26
	if bj != dp {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aH) {
		goto aT
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(G, base.F64_convert_i32_s(dq*(1-aH&3))) != 0 {
		goto b
	}
	goto a
aT:
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto aU
	}
	if base.F64_lt(G, float64(0)) != 0 {
		goto b
	}
	goto a
aU:
	bk = aH & 3
	if base.F64_ge(G, float64(0)) == 0 {
		goto aV
	}
	if 1 < uint32(bk) {
		goto a
	}
	if base.F64_lt(G, float64(1.073741824e+09)) != 0 {
		goto b
	}
aW:
	l = m.Env.PyObject_RichCompare(m, c, d, int32(0))
	a = m.M
	if l != 0 {
		goto aX
	}
	g = 287
	goto c
aV:
	if bk == 0 {
		goto b
	}
	if base.F64_gt(G, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aW
aX:
	dr = m.G18
	if l == dr {
		goto U
	}
	ds = m.G17
	if l == ds {
		goto U
	}
	dt = m.G5
	if l != dt {
		goto aY
	}
U:
	du = m.G18
	Z = base.B2i32(l == du)
aZ:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		r = Z
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm == 0 {
		aR = l
		aS = Z
		goto G
	}
	r = Z
	goto f
aY:
	dv = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Z = dv
	goto aZ
aO:
	dH = m.G27
	if J != dH {
		goto a0
	}
	if c == d {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G27
	if dI != dJ {
		goto h
	}
	by = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if by != -1 {
		goto T
	}
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto T
	}
	g = 287
	goto c
aP:
	dA = m.G10
	if bn != dA {
		goto h
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aO) {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_gt(H, base.F64_convert_i32_s(dB*(1-aO&3))) != 0 {
		goto b
	}
	goto a
aQ:
	bo = 3
	aJ = K & bo
	bp = aI & bo
	if !(uint32(aJ) <= uint32(bp)) {
		af = -1
		goto p
	}
	if !(uint32(bp) <= uint32(aJ)) {
		af = 1
		goto p
	}
	bq = 3
	br = int32(uint32(K) >> (uint(bq) % 32))
	bs = (br - int32(uint32(aI)>>(uint(bq)%32))) * (1 - aJ)
	if bs != 0 {
		af = bs
		goto p
	}
	L = br
	goto aR
a1:
	if uint64(base.I64_reinterpret_f64(H)<<1) < 18437736874454810624 {
		goto a2
	}
	if base.F64_gt(H, float64(0)) != 0 {
		goto b
	}
	goto a
a2:
	bv = aO & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto a3
	}
	if 1 < uint32(bv) {
		goto b
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		goto a
	}
a4:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(0))
	a = m.M
	if n != 0 {
		goto a5
	}
	g = 287
	goto c
a3:
	if bv == 0 {
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto a4
a5:
	dC = m.G18
	if n == dC {
		goto V
	}
	dD = m.G17
	if n == dD {
		goto V
	}
	dE = m.G5
	if n != dE {
		goto a6
	}
V:
	dF = m.G18
	aa = base.B2i32(n == dF)
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		r = aa
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx == 0 {
		aR = n
		aS = aa
		goto G
	}
	r = aa
	goto f
a6:
	dG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aa = dG
	goto a7
a0:
	dL = m.G31
	if J != dL {
		goto a8
	}
	if c == d {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = m.G31
	if bz != dM {
		goto a9
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab < aP {
		goto ba
	}
	ac = aP
bb:
	if ac != 0 {
		goto bc
	}
	if ab == 0 {
		goto b
	}
	goto a
a8:
	dS = m.G32
	if J != dS {
		goto h
	}
	if c == d {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G32
	if bC != dT {
		goto bd
	}
	dU = Fn7627(m, c, d)
	a = m.M
	B = dU
	goto g
a9:
	dQ = m.G32
	if bz != dQ {
		goto h
	}
	dR = Fn7626(m, c, d)
	a = m.M
	B = dR
	goto g
bc:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aQ = dN - dO
	if ac < 2 {
		ad = aQ
		goto W
	}
	if aQ != 0 {
		ad = aQ
		goto W
	}
	bA = 16
	dP = m.Env.Memcmp(m, c+bA, d+bA, ac)
	a = m.M
	ad = dP
W:
	if ad != 0 {
		goto be
	}
	bB = ab - aP
bf:
	if 0 <= bB {
		goto a
	}
	goto b
ba:
	ac = ab
	goto bb
be:
	bB = ad
	goto bf
bd:
	dV = m.G31
	if bC != dV {
		goto h
	}
	dW = Fn7628(m, c, d)
	a = m.M
	B = dW
	goto g
aN:
	dX = m.G18
	if o == dX {
		goto X
	}
	dY = m.G17
	if o == dY {
		goto X
	}
	dZ = m.G5
	if o != dZ {
		goto bg
	}
X:
	d0 = m.G18
	ae = base.B2i32(o == d0)
bh:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		r = ae
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		r = ae
		goto f
	}
	aR = o
	aS = ae
	goto G
bg:
	d1 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ae = d1
	goto bh
aK:
	bF = 0 - N
	goto aL
ap:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Y
	}
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bI, d7)
	a = m.M
	if d8 != 0 {
		goto bi
	}
	g = 288
	goto c
Y:
	bJ = Fn7494(m, aT)
	a = m.M
	if bJ != 0 {
		f = bJ
		goto J
	}
	g = 288
	goto c
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aq:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto bj
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bM, ec)
	a = m.M
	if ed == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bN = Fn7494(m, aU)
	a = m.M
	if bN == 0 {
		goto e
	}
	p = bN
	goto K
ar:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
bk:
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
bl:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto Z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	Q = aV
	bS = b + 72
	C = aW
	bT = 2
	goto as
au:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bZ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bZ + 1
bm:
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b0 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto aa
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	b3 = 3
	D = aX
	R = ah
	b4 = b + 72
	goto av
aw:
	eq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	if -1 < er {
		goto q
	}
	if -1 < cl {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if es&1073741824 == 0 {
		goto q
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if et&64 == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aZ == 0 {
		goto bo
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cm < 1 {
		i = q
		e = w
		goto d
	}
	cn = cm
	a0 = aZ + 16
bp:
	eu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eu == s {
		goto u
	}
	co = cn + -1
	if co == 0 {
		i = q
		e = w
		goto d
	}
	cn = co
	a0 = a0 + 4
	goto bp
q:
	ew = m.Env.PyErr_GivenExceptionMatches(m, x, s)
	a = m.M
	a2 = ew
	goto P
bo:
	a1 = x
bq:
	if a1 == 0 {
		goto br
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cp != s {
		a1 = cp
		goto bq
	}
	goto u
br:
	ev = m.G24
	a2 = base.B2i32(s == ev)
	goto P
ax:
	ey = m.G26
	if a3 != ey {
		goto bs
	}
	ez = m.G26
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+44))
	eB = m.T0[eA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ak = eB
ab:
	if ak == 0 {
		i = 291
		e = w
		goto d
	}
	y = ak
	goto Q
bs:
	eC = m.G10
	if a3 == eC {
		eD = m.G10
		eE = *(*int32)(unsafe.Add(a, uint32(eD)+44))
		eF = m.T0[eE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ak = eF
		goto ab
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[231])))
	eI = m.Env.PyObject_Format(m, c, eH)
	a = m.M
	ak = eI
	goto ab
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	U = Fn7484(m, eM, b+76, -2147483647)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	if U == 0 {
		i = S
		e = cu
		goto d
	}
	F = 0
	Fn7520(m, U, F, F, F)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		i = S
		e = F
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		i = S
		e = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	i = S
	e = F
	goto d
}
func Fn8483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, dZ, b, d0, a4, a5, bB, a6, d1, d2, y, az, d3, d4, d5, aA int32
	var bC, j, Z, c, aB, d6, d7, d8, bD, bE, r, bF, a7, d9, ea, g int32
	var bG, bH, a8, eb, ec, ed, bI, bJ, a9, aC, ee, ba, l, bK, aa, i int32
	var aD, ef, aE, O, bb, P, s, eg, e, bL, bM, eh, ei, bN, bO, aF int32
	var bP, ej, bQ, bc, bR, bS, ab, ek, el, em, en, bd, bT, bU, bV, eo int32
	var ep, eq, ac, bW, be, bX, bf, bY, bZ, aG, h, b0, b1, bg, er, bh int32
	var Q, b2, b3, b4, b5, b6, es, b7, b8, et, eu, ev, ew, ex, z, A int32
	var b9, ca, f, cb, cc, cd, n, ce, cf, cg, ad, ey, bi, B, ez, ch int32
	var bj, ci, bk, cj, eA, C, D, E, ck, eB, bl, eC, ae, cl, cm, eD int32
	var eE, eF, cn, bm, t, eG, co, eH, cp, eI, eJ, k, cq, cr, cs, ct int32
	var cu, cv, cw, eK, eL, eM, eN, d, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, eO, eP, eQ, cK, eR, cL, cM, eS, eT, R, S int32
	var cN, cO, bn, bo, cP, cQ, u, aH, aI, F, cR, o, cS, cT, cU, cV int32
	var bp, cW, aJ, cX, eU, eV, cY, cZ, aK, aL, eW, eX, eY, eZ, c0, bq int32
	var c1, c2, br, c3, c4, c5, e0, aM, e1, G, H, I, c6, c7, e2, c8 int32
	var e3, bs, e4, af, c9, da, e5, e6, e7, db, p, e8, dc, e9, dd, fa int32
	var fb, q, de, df, v, fc, dg, fd, dh, fe, ff, bt, fg, fh, fi, fj int32
	var di, bu, w, dj, dk, dl, dm, dn, aN, do, fk, fl, dp, dq, dr, ds int32
	var ag, ah, ai, aj, ak, dt, T, U, V, W, X, Y, du, dv, al, am int32
	var an, ao, ap, dw, dx, aO, dy, dz, dA, dB, dC, dD, aP, dE, dF, bv int32
	var bw, dG, bx, aq, by, aQ, dH, dI, aR, dJ, dK, dL, dM, dN, fm, bz int32
	var aS, aT, aU, aV, aW, dO, ar, as, at, au, av, aw, aX, aY, aZ, a0 int32
	var a1, a2, dP, dQ, J, x, K, L, N, dR, dS, dT, dU, dV, dW, a3 int32
	var dX, dY, ax, ay int32
	var fn int64
	_, _, _, _, _ = d5, d8, en, eq, ev
	bA = 0
	dZ = m.G0
	b = dZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	d0 = m.G1
	fn = *(*int64)(unsafe.Add(a, uint32(d0)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fn
	if l3 == bA {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto b
	}
	if a4 == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 74244
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 125320
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aB+124861, b+48)
	a = m.M
b:
	dw = m.G1
	Fn8325(m, dw+74218, 846, dw+2515)
	a = m.M
	ax = 0
	ay = b
e:
	m.G0 = ay + 128
	return ax
f:
	if K == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if L == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	if N == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if a3 == 0 {
		ax = J
		ay = x
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dX {
		ax = J
		ay = x
		goto e
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dY
	if dY != 0 {
		ax = J
		ay = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ax = J
	ay = x
	goto e
E:
	dP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dP {
		J = aX
		x = aY
		K = aZ
		L = a0
		N = a2
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ
	if dQ != 0 {
		J = aX
		x = aY
		K = aZ
		L = a0
		N = a2
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	J = aX
	x = aY
	K = aZ
	L = a0
	N = a2
	goto f
g:
	if av == 0 {
		J = ar
		x = as
		K = at
		L = au
		N = aw
		goto f
	}
	aX = ar
	aY = as
	aZ = at
	a0 = au
	a1 = av
	a2 = aw
	goto E
F:
	if 1073741823 < bz {
		ar = aS
		as = b
		at = aT
		au = aU
		av = aV
		aw = aW
		goto g
	}
	dO = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		ar = aS
		as = b
		at = aT
		au = aU
		av = aV
		aw = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = aS
	as = b
	at = aT
	au = aU
	av = aV
	aw = aW
	goto g
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aQ == 0 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dH {
		goto m
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dI
	if dI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	if aq == 0 {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	dN = m.G1
	Fn8325(m, dN+74218, dG, dN+2515)
	a = m.M
	if c != 0 {
		goto ar
	}
	ar = 0
	as = b
	at = bv
	au = bw
	av = bx
	aw = by
	goto g
H:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aP == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	bv = dz
	bw = dA
	dG = dB
	bx = dy
	aq = dC
	by = dD
	goto G
I:
	aO = 0
	dy = Z
	dz = aO
	dA = aO
	dB = dx
	dC = aO
	dD = aO
	goto H
as:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto at
	}
	dx = 858
	goto I
au:
	if y == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
q:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	c = m.Env.PyList_New(m, Z)
	a = m.M
	if c != 0 {
		goto as
	}
	dx = 857
	goto I
C:
	if l2 != 1 {
		goto aq
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bC {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bC + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	j = aA
	goto q
D:
	a6 = 0
	d1 = m.G1
	d2 = Fn8451(m, l3, l1+l2<<2, b+104, a6, b+100, l2, a4, d1+74244, a6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d2 < a6 {
		goto au
	}
	if l2 != 0 {
		j = y
		goto q
	}
	if y != 0 {
		j = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 74244
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 125320
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, az+124861, b+80)
	a = m.M
	goto b
ap:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto D
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bF + 1
ax:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	g = m.Env.PyObject_VectorcallMethod(m, ea, b+104, int32(-2147483647), a7)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if g == 0 {
		a8 = 0
		bv = a8
		bw = a8
		dG = 859
		bx = r
		aq = a7
		by = a8
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = m.G14
	if eb != ec {
		goto K
	}
	ed = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, g)
	a = m.M
	if ed == 0 {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if bI <= 1073741823 {
		goto ay
	}
	i = g
h:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	ef = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ef < 1 {
		G = aD
		H = aD
		I = aD
		goto az
	}
	aE = 0
	O = aE
	bb = aE
	P = aE
	s = aE
aA:
	eg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = *(*int32)(unsafe.Add(a, uint32(eg+bb<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eh = m.G13
	if bM == eh {
		goto aC
	}
	ei = m.G14
	if bM != ei {
		goto aD
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bN != 2 {
		ab = bN
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bP {
		bQ = bO
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bP + 1
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = ej
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bc = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bR + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bf = aF
M:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f = bf
r:
	if O == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == cd {
		goto t
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	cg = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bi = ey
aG:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	if B == 0 {
		goto aH
	}
	ez = m.G5
	if B != ez {
		goto aI
	}
aH:
	ch = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if ch != 0 {
		bi = ch
		goto aG
	}
	bj = 0
	C = bj
	D = bj
	E = bj
aJ:
	ck = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[234])))
	bl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[235])))
	eC = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, eB, bl, eC)
	a = m.M
	if ae == 0 {
		goto aK
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	t = ae
aM:
	eG = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[236])))
	eH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cp == 0 {
		goto aN
	}
	eI = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, t, co)
	a = m.M
	k = eI
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	if k == 0 {
		aK = t
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if cv == cs {
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto P
	}
	eK = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, f)
	a = m.M
	d = eK
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		goto aP
	}
	aK = 0
u:
	Fn8281(m, aK)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	eW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8281(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	eX = m.G36
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = Fn8480(m, ad, eY)
	a = m.M
	if eZ == aL {
		goto aQ
	}
	c0 = m.G1
	Fn8325(m, c0+74218, 861, c0+2515)
	a = m.M
	Fn8471(m, ad, b+124, b+116, b+120)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c1 {
		goto R
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2
	if c2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
S:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c5
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8281(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	Fn8472(m, ad, E, C, D)
	a = m.M
	aM = s
T:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cg < e1 {
		O = f
		bb = cg
		P = n
		s = aM
		goto aA
	}
	G = f
	H = n
	I = aM
az:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c6 {
		goto U
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	e2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if e2 == 0 {
		goto aR
	}
	c8 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[234])))
	bs = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[237])))
	e4 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, e3, bs, e4)
	a = m.M
	if af == 0 {
		goto aS
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		p = af
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c9 + 1
	p = af
V:
	e8 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[238])))
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if dd == 0 {
		goto aT
	}
	fa = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, p, dc)
	a = m.M
	q = fa
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q == 0 {
		dt = p
		goto W
	}
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	v = m.Env.PyDict_Copy(m, r)
	a = m.M
	if v == 0 {
		goto Y
	}
	fc = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[239])))
	fd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fd)+64))
	if dh == 0 {
		goto aV
	}
	fe = m.G1
	ff = m.Env.Py_EnterRecursiveCall(m, fe+12782)
	a = m.M
	if ff != 0 {
		goto v
	}
	bt = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, q, dg, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bt == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	w = bt
aX:
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		goto Z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dl {
		goto aa
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dm
	if dm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dn <= aN {
		goto ab
	}
	if aN <= dn>>1 {
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = do + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN + 1
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fk+aN<<2))) = w
aZ:
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dp {
		goto ac
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dq
	if dq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
aR:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if dr <= 1073741823 {
		goto a0
	}
	aX = c
	aY = b
	aZ = G
	a0 = H
	a1 = r
	a2 = I
	goto E
c:
	dy = r
	dz = al
	dA = am
	dB = an
	dC = ao
	dD = ap
	goto H
ad:
	al = G
	am = H
	an = 872
	ao = 0
	ap = I
	goto c
i:
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		al = U
		am = V
		an = W
		ao = X
		ap = Y
		goto c
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dv
	if dv != 0 {
		al = U
		am = V
		an = W
		ao = X
		ap = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	al = U
	am = V
	an = W
	ao = X
	ap = Y
	goto c
ae:
	if 1073741823 < ba {
		goto af
	}
	bK = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		i = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
	if aa == 1073741823 {
		i = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		i = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = l
	goto h
K:
	a9 = m.Env.PySequence_List(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	if a9 != 0 {
		goto a1
	}
	aC = 0
	T = g
	U = aC
	V = aC
	W = 859
	X = aC
	Y = aC
	goto i
ay:
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	ba = bJ
	l = g
	goto ae
a1:
	ee = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = ee
	l = a9
	goto ae
W:
	T = dt
	U = G
	V = H
	W = 872
	X = 0
	Y = I
	goto i
Y:
	al = G
	am = H
	an = 872
	ao = 0
	ap = I
	goto c
d:
	T = i
	U = ag
	V = ah
	W = ai
	X = aj
	Y = ak
	goto i
aQ:
	Fn8472(m, ad, E, C, D)
	a = m.M
	ag = f
	ah = n
	ai = 861
	aj = 0
	ak = s
	goto d
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		f = Q
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		f = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = Q
	goto r
a:
	ag = O
	ah = P
	ai = z
	aj = A
	ak = s
	goto d
aD:
	aG = 859
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto a3
	}
	z = aG
	A = 0
	goto a
a4:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	bW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bW + 1
a5:
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bX {
		bf = ac
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bX + 1
	bf = ac
	goto M
L:
	if ab < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ek = m.G1
	el = m.G9
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+124945, b)
	a = m.M
	z = 859
	A = 0
	goto a
aC:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bS == 2 {
		goto a4
	}
	ab = bS
	goto L
a6:
	bd = 0
	bT = 859
	if ab < bd {
		z = bT
		A = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	bU = m.G1
	if ab == 1 {
		goto a7
	}
	bV = 27635
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU + bV
	eo = m.G9
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, bU+53039, b+16)
	a = m.M
	z = bT
	A = bd
	goto a
a7:
	bV = 125320
	goto a8
a3:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto ag
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	er = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(er)+112))
	Q = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	if Q == bg {
		b3 = bg
		goto a9
	}
	b2 = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b2
	if b2 != 0 {
		goto ba
	}
	b3 = 1
a9:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto ah
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	b6 = 0
	es = Fn8461(m)
	a = m.M
	if es != 0 {
		z = aG
		A = b6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b7 = m.G1
	if Q != 0 {
		goto bb
	}
	b8 = 27635
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7 + b8
	et = m.G9
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, b7+53039, b+32)
	a = m.M
	z = aG
	A = b6
	goto a
ba:
	ew = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ex = Fn8465(m, ew, 2)
	a = m.M
	if 0 <= ex {
		goto a2
	}
	z = aG
	A = h
	goto a
bb:
	b8 = 125320
	goto bc
aI:
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ci + 1
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cj + 1
be:
	eA = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = eA
	E = bk
	goto aJ
aK:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto ai
	}
	eD = m.G22
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cm, eE)
	a = m.M
	if eF != 0 {
		goto bf
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	aK = cn
	goto u
ai:
	bm = Fn8328(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	if bm != 0 {
		t = bm
		goto aM
	}
	aK = 0
	goto u
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aN:
	eJ = m.Env.PyObject_GetAttr(m, t, co)
	a = m.M
	k = eJ
	goto aO
P:
	if cu == 0 {
		goto bg
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if eL != 0 {
		eM = Fn8484(m, k, f)
		a = m.M
		d = eM
		goto Q
	}
bg:
	eN = Fn8485(m, k, f)
	a = m.M
	d = eN
	goto Q
aP:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cz
	if s == cz {
		goto w
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto w
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	if E == cC {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cD {
		goto x
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		goto z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cJ = 0
	eO = m.Env.PyObject_DelItem(m, j, f)
	a = m.M
	if !(cJ <= eO) {
		ag = f
		ah = n
		ai = 865
		aj = cJ
		ak = d
		goto d
	}
	eP = m.G5
	if n == eP {
		goto ak
	}
	eQ = m.G5
	if d != eQ {
		goto bh
	}
	cK = 0
	eR = m.Env.PyDict_SetItem(m, r, f, n)
	a = m.M
	cL = m.G5
	if cK <= eR {
		aM = cL
		goto T
	}
	ag = f
	ah = n
	ai = 868
	aj = cK
	ak = cL
	goto d
al:
	ag = f
	ah = n
	ai = 870
	aj = bp
	ak = d
	goto d
ak:
	aM = d
	goto T
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = m.G12
	if eS == eT {
		goto bj
	}
	u = 0
	aH = -2147483647
	aI = b + 108
	F = d
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	cR = 0
	o = Fn8310(m, F, aI, aH, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	if u == cR {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto am
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	if o == bp {
		goto al
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cW <= aJ {
		goto an
	}
	if aJ <= cW>>1 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cX + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ + 1
	eU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eU+aJ<<2))) = o
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cY {
		goto ao
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	if cZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ak
bj:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cN {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cN + 1
bm:
	cO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cO {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cO + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	bn = 2
	bo = b + 104
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		u = R
		aH = bn
		aI = bo
		F = S
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		u = R
		aH = bn
		aI = bo
		F = S
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = R
	aH = bn
	aI = bo
	F = S
	goto A
an:
	eV = m.Env.PyList_Append(m, c, o)
	a = m.M
	if eV == -1 {
		goto al
	}
	goto bl
aS:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bo
	}
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, da, e6)
	a = m.M
	if e7 == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	db = Fn8328(m, bs)
	a = m.M
	if db == 0 {
		goto ad
	}
	p = db
	goto V
aT:
	fb = m.Env.PyObject_GetAttr(m, p, dc)
	a = m.M
	q = fb
	goto aU
aV:
	bu = m.Env.PyObject_Call(m, q, dg, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	if bu == 0 {
		dt = v
		goto W
	}
	w = bu
	goto aX
v:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	T = v
	U = G
	V = H
	W = 872
	X = di
	Y = I
	goto i
aW:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg != 0 {
		goto v
	}
	fh = m.G1
	fi = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	m.Env.PyErr_SetString(m, fj, fh+51519)
	a = m.M
	goto v
ab:
	fl = m.Env.PyList_Append(m, c, w)
	a = m.M
	if fl == -1 {
		goto Y
	}
	goto aZ
a0:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	bz = ds
	aS = c
	aT = G
	aU = H
	aV = r
	aW = I
	goto F
ar:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = fm
	aS = 0
	aT = bv
	aU = bw
	aV = bx
	aW = by
	goto F
}
func Fn9618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, c, aZ, dp, Y, a0, aB, a1, aC, a2, dq, dr, aD, a3, aE, a4 int32
	var Z, ds, dt, du, dv, dw, a5, aF, aG, a6, dx, a7, a8, aH, B, C int32
	var dy, dz, dA, dB, a9, ba, aa, f, aI, bb, dC, bc, bd, s, dD, dE int32
	var be, bf, bg, bh, bi, b, bj, dF, dG, dH, dI, bk, bl, aJ, bm, dJ int32
	var bn, ab, bo, dK, bp, bq, t, dL, dM, br, bs, bt, bu, u, bv, dN int32
	var H, dO, dP, dQ, dR, dS, h, bw, bx, dT, dU, by, I, ac, bz, bA int32
	var bB, bC, bD, dV, ad, aK, bE, ae, bF, af, bG, dW, bH, bI, v, dX int32
	var dY, bJ, bK, bL, bM, w, bN, dZ, J, d0, d1, d2, d3, d4, i, bO int32
	var bP, d5, d6, bQ, K, ag, bR, bS, bT, bU, bV, d7, ah, aL, bW, ai int32
	var bX, aj, bY, d8, bZ, b0, x, d9, ea, b1, b2, b3, b4, y, b5, eb int32
	var L, ec, ed, ee, ef, eg, j, b6, b7, eh, ei, b8, N, ak, b9, ca int32
	var cb, cc, cd, al, am, ce, cf, ej, an, aM, cg, ao, ch, ap, ci, ek int32
	var cj, ck, z, el, em, cl, cm, cn, co, A, cp, en, O, eo, ep, eq int32
	var er, es, k, cq, cr, et, eu, cs, P, aq, ct, cu, cv, cw, cx, ar int32
	var as, cy, cz, ev, at, aN, cA, au, cB, ew, aO, ex, Q, cC, cD, ey int32
	var ez, eA, cE, n, eB, cF, eC, cG, eD, eE, p, av, cH, eF, eG, aP int32
	var aQ, cI, cJ, cK, cL, D, cM, R, cN, eH, l, cO, cP, cQ, cR, E int32
	var g, cS, eI, eJ, eK, cT, eL, eM, eN, cU, eO, eP, eQ, S, eR, eS int32
	var eT, eU, F, T, eV, eW, aR, aS, cV, cW, cX, cY, cZ, U, G, c0 int32
	var q, c1, c2, c3, c4, c5, c6, V, c7, c8, c9, da, aT, db, d, e int32
	var dc, o, r, dd, de, aw, df, dg, ax, dh, di, W, ay, eX, eY, eZ int32
	var az, dj, dk, aA, dl, dm, dn, X int32
	var e0, aU, aV, aW, aX, aY int64
	_, _, _, _, _, _, _ = du, dD, dL, dX, d9, el, eZ
	do = m.G0
	c = do - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aZ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dp
	e0 = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e0
	if l3 == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto v
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto w
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 41557
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 27635
	ds = m.G15
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, Z+124861, c)
	a = m.M
f:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aA == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dl {
		goto i
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm
	if dm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dn = m.G1
	Fn9498(m, dn+41523, 108, dn+2696)
	a = m.M
	X = 0
g:
	m.G0 = c + 80
	return X
e:
	az = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if az == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay + 41557
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 27635
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, ay+124861, c+32)
	a = m.M
	goto e
ab:
	W = B + 2
	goto c
ac:
	W = B + 3
	goto c
h:
	ba = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[242])))
	f = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[243])))
	if bb < 1 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if dC != 28 {
		goto x
	}
	bc = m.G1
	bd = bb + -1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[243]))) = bd
	s = *(*int32)(unsafe.Add(a, uint32(bc+1042852+bd<<2)+832))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(s))) = aU
	dD = m.Env.PyObject_Init(m, s, aa)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	b = s
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
ae:
	dF = m.G18
	if f == dF {
		goto y
	}
	dG = m.G17
	if f == dG {
		goto y
	}
	dH = m.G5
	if f != dH {
		goto af
	}
y:
	dI = m.G18
	bl = base.B2i32(f == dI)
ag:
	if bl != 0 {
		goto ah
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bm {
		o = aJ
		r = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bm + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = dJ
	r = b
b:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aw == 0 {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto j
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax == 0 {
		X = o
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dh {
		X = o
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = di
	if di != 0 {
		X = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	X = o
	goto g
A:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aH = l2
		goto ai
	}
	aF = l2
	aG = c + 72 + l2<<2
	a6 = a5
aj:
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dx == 0 {
		W = aF
		goto c
	}
	a7 = aF + 1
	a8 = a6 + -1
	if a8 != 0 {
		aF = a7
		aG = aG + 4
		a6 = a8
		goto aj
	}
	aH = a7
ai:
	if uint32(l2+1) < 3 {
		goto h
	}
	B = aH
	C = c + 72 + aH<<2
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if dy == 0 {
		W = B
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dz != 0 {
		goto al
	}
	W = B + 1
	goto c
Y:
	dv = m.G1
	dw = Fn9603(m, l3, a0, c+56, c+72, l2, Y, dv+41557)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto A
v:
	if l2 != 2 {
		goto aa
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aE
	goto h
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	dq = m.G1
	dr = Fn9603(m, l3, a0, c+56, c+72, l2, Y, dq+41557)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB
	goto w
al:
	dA = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dA == 0 {
		goto ab
	}
	dB = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dB == 0 {
		goto ac
	}
	a9 = B + 4
	if a9 != 2 {
		B = a9
		C = C + 16
		goto ak
	}
	goto h
a:
	dc = m.G1
	Fn9498(m, dc+41523, e, dc+2696)
	a = m.M
	o = 0
	r = d
	goto b
x:
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	be = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, aa, 0)
	a = m.M
	if be != 0 {
		b = be
		goto ad
	}
	bf = 108
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		d = bg
		e = bf
		goto a
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	d = bi
	e = bf
	goto a
af:
	bk = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto ag
	}
	d = b
	e = 109
	goto a
ah:
	bn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[244])))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[245])))
	if bo < 1 {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if dK != 28 {
		goto B
	}
	bp = m.G1
	bq = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[245]))) = bq
	t = *(*int32)(unsafe.Add(a, uint32(bp+1042852+bq<<2)+868))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(t))) = aV
	dL = m.Env.PyObject_Init(m, t, ab)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	u = t
aq:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ar:
	dN = m.G2
	H = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	dP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247])))
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[248])))
	dR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[249])))
	dS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[250])))
	h = Fn9620(m, dO, dN+5229, dP, u, dQ, dR, dS)
	a = m.M
	if h == 0 {
		I = u
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = m.G13
	if dT != dU {
		goto as
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if by <= 1073741823 {
		goto at
	}
	ae = h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	bF = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[251])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[252])))
	if bG < 1 {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dW != 28 {
		goto D
	}
	bH = m.G1
	bI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[252]))) = bI
	v = *(*int32)(unsafe.Add(a, uint32(bH+1042852+bI<<2)+904))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(v))) = aW
	dX = m.Env.PyObject_Init(m, v, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	w = v
au:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN + 1
av:
	dZ = m.G2
	J = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[246])))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[253])))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[248])))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[249])))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[250])))
	i = Fn9620(m, d0, dZ+5230, d1, w, d2, d3, d4)
	a = m.M
	if i == 0 {
		K = w
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = m.G13
	if d5 != d6 {
		goto aw
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bQ <= 1073741823 {
		goto ax
	}
	ai = i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	bX = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[254])))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[255])))
	if bY < 1 {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if d8 != 28 {
		goto F
	}
	bZ = m.G1
	b0 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[255]))) = b0
	x = *(*int32)(unsafe.Add(a, uint32(bZ+1042852+b0<<2)+940))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(x))) = aX
	d9 = m.Env.PyObject_Init(m, x, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	y = x
ay:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
az:
	eb = m.G2
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[246])))
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[248])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[249])))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[250])))
	j = Fn9620(m, ec, eb+5231, ed, y, ee, ef, eg)
	a = m.M
	if j == 0 {
		N = y
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto G
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	eh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ei = m.G13
	if eh != ei {
		goto aA
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b8 <= 1073741823 {
		goto aB
	}
	ao = j
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	ch = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[257])))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[258])))
	if ci < 1 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if ek != 28 {
		goto H
	}
	cj = m.G1
	ck = ci + -1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[258]))) = ck
	z = *(*int32)(unsafe.Add(a, uint32(cj+1042852+ck<<2)+976))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(z))) = aY
	el = m.Env.PyObject_Init(m, z, ap)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	A = z
aC:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + 1
aD:
	en = m.G2
	O = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	ep = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[259])))
	eq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[248])))
	er = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[249])))
	es = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[250])))
	k = Fn9620(m, eo, en+5232, ep, A, eq, er, es)
	a = m.M
	if k == 0 {
		P = A
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cq {
		goto I
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cr
	if cr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	et = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eu = m.G13
	if et != eu {
		goto aE
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if cs <= 1073741823 {
		goto aF
	}
	au = k
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	cB = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[260])))
	aO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[261])))
	ex = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aO, ex)
	a = m.M
	if Q == 0 {
		goto aG
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		n = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC + 1
	n = Q
J:
	eB = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[262])))
	eC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cG == 0 {
		goto aH
	}
	eD = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, n, cF)
	a = m.M
	p = eD
aI:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto aJ
	}
	if 1073741823 < av {
		goto K
	}
	cH = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eG = m.G12
	if eF == eG {
		goto aK
	}
	D = 0
	cM = c + 60
	R = p
	cN = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eH
	l = Fn9493(m, R, cM, cN)
	a = m.M
	if D == 0 {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cO {
		goto s
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cP
	if cP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	E = 117
	if l == 0 {
		d = b
		e = E
		goto a
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto d
	}
	cS = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[263])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[264])))
	eK = m.Env.PyDict_SetItem(m, g, eI, eJ)
	a = m.M
	if eK < 0 {
		goto d
	}
	cT = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[265])))
	eM = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[266])))
	eN = m.Env.PyDict_SetItem(m, g, eL, eM)
	a = m.M
	if eN < 0 {
		goto d
	}
	cU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[267])))
	eP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[268])))
	eQ = m.Env.PyDict_SetItem(m, g, eO, eP)
	a = m.M
	if eQ < 0 {
		goto d
	}
	S = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[269])))
	eS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[250])))
	eT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[260])))
	eU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[270])))
	F = Fn9495(m, S+910952, eR, b, eS, eT, eU)
	a = m.M
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = g
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	if T == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	eV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eW = m.G12
	if eV == eW {
		goto aM
	}
	cZ = c + 60
	U = l
	G = 0
	c0 = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	q = Fn9493(m, U, cZ, c0)
	a = m.M
	if G == 0 {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	if q == 0 {
		d = b
		e = E
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= V {
		o = q
		r = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
	if V == 1073741823 {
		o = q
		r = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		o = q
		r = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	o = q
	r = b
	goto b
O:
	if 1073741823 < aN {
		au = at
		goto r
	}
	cA = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		au = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	au = at
	goto r
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	at = cx
	aN = ev
	goto O
P:
	cy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cy {
		d = b
		e = as
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cz
	if cz != 0 {
		d = b
		e = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	d = b
	e = as
	goto a
Q:
	if 1073741823 < aM {
		ao = an
		goto p
	}
	cg = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cg
	if cg != 0 {
		ao = an
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ao = an
	goto p
aP:
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	an = cd
	aM = ej
	goto Q
R:
	ce = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ce {
		d = b
		e = am
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cf
	if cf != 0 {
		d = b
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = b
	e = am
	goto a
S:
	if 1073741823 < aK {
		ae = ad
		goto l
	}
	bE = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		ae = ad
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ae = ad
	goto l
as:
	bD = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if bD != 0 {
		goto aQ
	}
	al = h
	am = 112
	goto R
at:
	bC = by + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	ad = h
	aK = bC
	goto S
k:
	ac = 112
	bz = m.G1
	Fn9498(m, bz+34032, ac, bz+2696)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bA {
		d = b
		e = ac
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bB
	if bB != 0 {
		d = b
		e = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = b
	e = ac
	goto a
B:
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+152))
	br = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, ab, 0)
	a = m.M
	if br != 0 {
		u = br
		goto aq
	}
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		I = bs
		goto k
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	I = bu
	goto k
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = bD
	aK = dV
	goto S
T:
	if 1073741823 < aL {
		ai = ah
		goto n
	}
	bW = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	if bW != 0 {
		ai = ah
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ai = ah
	goto n
aw:
	bV = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if bV != 0 {
		goto aR
	}
	ar = i
	as = 113
	goto P
ax:
	bU = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	ah = i
	aL = bU
	goto T
m:
	ag = 113
	bR = m.G1
	Fn9498(m, bR+34032, ag, bR+2696)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		d = b
		e = ag
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		d = b
		e = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = b
	e = ag
	goto a
D:
	dY = *(*int32)(unsafe.Add(a, uint32(af)+152))
	bJ = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if bJ != 0 {
		w = bJ
		goto au
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		K = bK
		goto m
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	K = bM
	goto m
aR:
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = bV
	aL = d7
	goto T
aA:
	cd = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if cd != 0 {
		goto aP
	}
	al = j
	am = 114
	goto R
aB:
	cc = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	an = j
	aM = cc
	goto Q
o:
	ak = 114
	b9 = m.G1
	Fn9498(m, b9+34032, ak, b9+2696)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		d = b
		e = ak
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		d = b
		e = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = b
	e = ak
	goto a
F:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	b1 = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if b1 != 0 {
		y = b1
		goto ay
	}
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		N = b2
		goto o
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	N = b4
	goto o
aE:
	cx = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if cx != 0 {
		goto aO
	}
	ar = k
	as = 115
	goto P
aF:
	cw = cs + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	at = k
	aN = cw
	goto O
q:
	aq = 115
	ct = m.G1
	Fn9498(m, ct+34032, aq, ct+2696)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		d = b
		e = aq
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		d = b
		e = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = b
	e = aq
	goto a
H:
	em = *(*int32)(unsafe.Add(a, uint32(ap)+152))
	cl = m.T0[em].(func(*base.Module, int32, int32) int32)(m, ap, 0)
	a = m.M
	if cl != 0 {
		A = cl
		goto aC
	}
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		P = cm
		goto q
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	P = co
	goto q
aG:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto U
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cD, ez)
	a = m.M
	if eA != 0 {
		goto aS
	}
	d = b
	e = 117
	goto a
U:
	cE = Fn9501(m, aO)
	a = m.M
	if cE != 0 {
		n = cE
		goto J
	}
	d = b
	e = 117
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aH:
	eE = m.Env.PyObject_GetAttr(m, n, cF)
	a = m.M
	p = eE
	goto aI
aJ:
	aT = 117
	if 1073741823 < av {
		d = b
		e = aT
		goto a
	}
	db = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		d = b
		e = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = b
	e = aT
	goto a
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cI + 1
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cJ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ + 1
aU:
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	D = aQ
	cM = c + 56
	R = aP
	cN = 2
	goto aL
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	if g == 0 {
		d = b
		e = E
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		d = b
		e = E
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	if da != 0 {
		d = b
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	e = E
	goto a
aM:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cV + 1
aV:
	cW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cW + 1
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto X
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	cZ = c + 56
	U = aR
	G = aS
	c0 = 2
	goto aN
}
func Fn9770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, dP, b, W, ar, aY, dQ, dR, r, dS, aZ, dT, a0, as, a1, dU int32
	var a2, dV, a3, at, a4, dW, a5, dX, a6, au, a7, dY, a8, dZ, a9, av int32
	var ba, d0, bb, d1, bc, aw, bd, d2, be, d3, bf, ax, bg, d4, bh, d5 int32
	var bi, d6, c, d7, bj, d8, bk, d9, bl, ea, bm, eb, bn, ec, bo, ed int32
	var n, X, ee, ef, eg, bp, bq, Y, br, bs, Z, bt, bu, aa, bv, bw int32
	var ab, bx, by, ac, bz, bA, ad, bB, bC, bD, ae, af, ay, az, aA, aB int32
	var ag, bE, eh, aC, ei, I, bF, bG, ej, ek, el, bH, e, em, bI, en int32
	var aD, eo, J, bJ, bK, ep, eq, er, bL, g, es, et, aE, aF, bM, bN int32
	var bO, bP, K, bQ, s, bR, bS, bT, bU, bV, bW, bX, bY, bZ, f, b0 int32
	var eu, aG, ev, L, b1, b2, ew, ex, ey, b3, h, ez, b4, eA, b5, eB int32
	var eC, i, b6, b7, b8, eD, eE, aH, aI, b9, ca, cb, cc, t, o, cd int32
	var ce, eF, p, cf, u, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, eG int32
	var cq, eH, aJ, eI, N, cr, cs, eJ, eK, eL, ct, j, eM, cu, eN, cv int32
	var eO, eP, k, cw, ah, cx, cy, eQ, eR, aK, aL, cz, cA, cB, cC, cD int32
	var O, cE, v, cF, cG, cH, cI, cJ, cK, cL, cM, ai, eS, cN, eT, aM int32
	var eU, P, cO, cP, eV, eW, eX, cQ, l, eY, eZ, aN, aO, cR, cS, cT int32
	var cU, cV, w, cW, Q, cX, cY, cZ, c0, c1, c2, c3, c4, aj, c5, d int32
	var e0, c6, e1, e2, c7, c8, c9, da, e3, e4, e5, e6, x, y, db, dc int32
	var dd, de, df, dg, dh, aP, R, S, T, U, di, aQ, aR, aS, aT, aU int32
	var aV, dj, z, A, B, C, D, E, F, G, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, H, dA, q, ak, dB, dC int32
	var al, dD, dE, am, dF, dG, an, dH, dI, ao, dJ, dK, ap, dL, dM, aq int32
	var dN, dO, V int32
	var aW, e7, e8, e9, fa int64
	_ = eg
	aX = 0
	dP = m.G0
	b = dP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	W = m.G1
	e7 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fa
	if l3 == aX {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar <= -1 {
		goto a
	}
	if ar == 0 {
		goto E
	}
	if l2 != 0 {
		goto F
	}
	aY = 0
	dQ = m.G1
	dR = Fn9762(m, l3, l1+l2<<2, b+32, b+64, aY, ar, dQ+13423)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dR < aY {
		goto ak
	}
	if r != 0 {
		as = r
		goto al
	}
	dS = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < aZ {
		goto am
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = aZ + 1
am:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	as = a0
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 != 0 {
		at = a1
		goto an
	}
	dU = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < a2 {
		goto ao
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = a2 + 1
ao:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	at = a3
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 != 0 {
		au = a4
		goto ap
	}
	dW = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < a5 {
		goto aq
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = a5 + 1
aq:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	au = a6
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 != 0 {
		av = a7
		goto ar
	}
	dY = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < a8 {
		goto as
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = a8 + 1
as:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	av = a9
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba != 0 {
		aw = ba
		goto at
	}
	d0 = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bb {
		goto au
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = bb + 1
au:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	aw = bc
at:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd != 0 {
		ax = bd
		goto av
	}
	d2 = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < be {
		goto aw
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = be + 1
aw:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	ax = bf
av:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bg != 0 {
		ae = bg
		af = as
		ay = at
		az = au
		aA = av
		aB = aw
		ag = ax
		goto G
	}
	d4 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bh {
		goto ax
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bh + 1
ax:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	ae = bi
	af = as
	ay = at
	az = au
	aA = av
	aB = aw
	ag = ax
G:
	bE = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[275])))
	aC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[276])))
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aC, ei)
	a = m.M
	if I == 0 {
		goto ay
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		e = I
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	e = I
H:
	em = m.G5
	if af == em {
		goto az
	}
	bI = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[275])))
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[277])))
	eo = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, en, aD, eo)
	a = m.M
	if J == 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		g = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
	g = J
I:
	es = *(*int32)(unsafe.Add(a, uint32(g)+4))
	et = m.G12
	if es == et {
		goto aB
	}
	K = g
	bQ = -2147483647
	s = 0
	bR = b + 36
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bS = Fn9643(m, K, bR, bQ)
	a = m.M
	if s == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto J
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if bS == 0 {
		goto f
	}
	f = bS
K:
	b0 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[275])))
	aG = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[278])))
	ev = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aG, ev)
	a = m.M
	if L == 0 {
		goto aD
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		h = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b1 + 1
	h = L
L:
	ez = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[279])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if b5 == 0 {
		goto aE
	}
	eB = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, h, b4)
	a = m.M
	i = eB
aF:
	b6 = 500
	if i != 0 {
		goto aG
	}
	R = h
	S = 0
	T = b6
	U = f
c:
	di = 0
	aQ = di
	aR = R
	aS = S
	aT = T
	aU = di
	aV = U
M:
	dj = 0
	z = dj
	A = aQ
	B = aR
	C = dj
	D = aS
	E = aT
	F = aU
	G = aV
N:
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dl
	if dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if G == 0 {
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dm {
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dn
	if dn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < do {
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dp
	if dp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	if B == 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto i
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if F == 0 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		goto j
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if z == 0 {
		H = E
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dy {
		H = E
		goto b
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dz
	if dz != 0 {
		H = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	H = E
b:
	dA = m.G1
	Fn9657(m, dA+13408, H, dA+2429)
	a = m.M
	q = 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ak == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		V = q
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		V = q
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		V = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = q
d:
	m.G0 = b + 96
	return V
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto v
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	if bw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	bD = m.G1
	Fn9657(m, bD+13408, 417, bD+2429)
	a = m.M
	V = 0
	goto d
ak:
	if r == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 13423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27635
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, X+124861, b)
	a = m.M
	goto a
E:
	if l2 != 0 {
		goto F
	}
	d6 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(d6)))
	if c < 1073741824 {
		goto aH
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
aI:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
aJ:
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d9
aK:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ea
aL:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eb
aM:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ec
P:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	ae = n
	af = n
	ay = n
	az = n
	aA = n
	aB = n
	ag = n
	goto G
aN:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	if 1073741817 < c {
		goto P
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = c + 7
	goto P
aO:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	if c != 1073741819 {
		goto aN
	}
	goto aM
aP:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	if c < 1073741820 {
		goto aO
	}
	goto aL
aQ:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	if c != 1073741821 {
		goto aP
	}
	goto aK
aR:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	if c < 1073741822 {
		goto aQ
	}
	goto aJ
aH:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	if c != 1073741823 {
		goto aR
	}
	goto aI
ay:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto Q
	}
	ej = m.G22
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bG, ek)
	a = m.M
	if el != 0 {
		goto aS
	}
	H = 497
	goto b
Q:
	bH = Fn9660(m, aC)
	a = m.M
	if bH != 0 {
		e = bH
		goto H
	}
	H = 497
	goto b
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
f:
	aP = 0
	R = aP
	S = aP
	T = 499
	U = aP
	goto c
az:
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		f = bX
		goto K
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	f = bZ
	goto K
aA:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aT
	}
	ep = m.G22
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bK, eq)
	a = m.M
	if er == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bL = Fn9660(m, aD)
	a = m.M
	if bL == 0 {
		goto f
	}
	g = bL
	goto I
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bM {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bM + 1
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bN + 1
aV:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	K = aE
	bQ = 2
	s = aF
	bR = b + 32
	goto aC
S:
	dh = 0
	R = dh
	S = dh
	T = 500
	U = f
	goto c
aD:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aW
	}
	ew = m.G22
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, b2, ex)
	a = m.M
	if ey == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn9660(m, aG)
	a = m.M
	if b3 == 0 {
		goto S
	}
	h = b3
	goto L
aE:
	eC = m.Env.PyObject_GetAttr(m, h, b4)
	a = m.M
	i = eC
	goto aF
aG:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eE = m.G12
	if eD == eE {
		goto aX
	}
	t = i
	o = 0
	cd = b + 32 | 4
	ce = -2147483648
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	eF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[280])))
	if p == 0 {
		cn = t
		co = o
		goto aZ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
a0:
	u = m.Env.PyObject_Vectorcall(m, t, cd, ce, p)
	a = m.M
	if o == 0 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if u != 0 {
		goto a1
	}
	cm = 0
	cn = cm
	co = cm
aZ:
	cp = 0
	aQ = cn
	aR = cp
	aS = cp
	aT = b6
	aU = co
	aV = f
	goto M
aX:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b9 + 1
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
a3:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	t = aH
	o = aI
	cd = b + 32
	ce = 1
	goto aY
a1:
	eG = m.G5
	if ag == eG {
		goto a4
	}
	cq = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[275])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[278])))
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aJ, eI)
	a = m.M
	if N == 0 {
		goto a5
	}
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cr {
		j = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cr + 1
	j = N
X:
	eM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[281])))
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cv == 0 {
		goto a6
	}
	eO = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, j, cu)
	a = m.M
	k = eO
a7:
	cw = 501
	if k != 0 {
		goto a8
	}
	ah = 0
	z = ah
	A = ah
	B = ah
	C = j
	D = u
	E = cw
	F = ah
	G = f
	goto N
Y:
	R = 0
	S = u
	T = 501
	U = f
	goto c
A:
	eS = m.G5
	if ae == eS {
		goto a9
	}
	cN = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[275])))
	aM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[282])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eT, aM, eU)
	a = m.M
	if P == 0 {
		goto ba
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cO {
		l = P
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cO + 1
	l = P
Z:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eZ = m.G12
	if eY == eZ {
		goto bb
	}
	cV = b + 36
	w = 0
	cW = -2147483647
	Q = l
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	cX = Fn9643(m, Q, cV, cW)
	a = m.M
	if w == 0 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	if cX == 0 {
		goto C
	}
	aj = cX
ab:
	c5 = 497
	d = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if d == 0 {
		df = aj
		dg = c5
		goto ac
	}
	e0 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < c6 {
		goto bd
	}
	e1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(e1))) = c6 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	e2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e2
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if c9 == 0 {
		goto ad
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto ad
	}
	e3 = m.T0[da].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	x = e3
ae:
	if x != 0 {
		goto be
	}
	y = 0
	z = d
	A = y
	B = y
	C = y
	D = y
	E = c5
	F = y
	G = y
	goto N
a4:
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		ai = cK
		goto A
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	ai = cM
	goto A
a5:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bf
	}
	eJ = m.G22
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cs, eK)
	a = m.M
	if eL == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	ct = Fn9660(m, aJ)
	a = m.M
	if ct == 0 {
		goto Y
	}
	j = ct
	goto X
a6:
	eP = m.Env.PyObject_GetAttr(m, j, cu)
	a = m.M
	k = eP
	goto a7
a8:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eR = m.G12
	if eQ == eR {
		goto bg
	}
	cD = b + 36
	O = k
	cE = -2147483647
	v = 0
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	cF = Fn9643(m, O, cD, cE)
	a = m.M
	if v == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	if cF != 0 {
		ai = cF
		goto A
	}
	R = 0
	S = u
	T = cw
	U = f
	goto c
bg:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cz + 1
bi:
	cA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cA + 1
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	cD = b + 32
	O = aK
	cE = 2
	v = aL
	goto bh
ac:
	aQ = ai
	aR = df
	aS = u
	aT = dg
	aU = 0
	aV = f
	goto M
C:
	df = 0
	dg = 502
	goto ac
a9:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		aj = c2
		goto ab
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	aj = c4
	goto ab
ba:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bk
	}
	eV = m.G22
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cP, eW)
	a = m.M
	if eX == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cQ = Fn9660(m, aM)
	a = m.M
	if cQ == 0 {
		goto C
	}
	l = cQ
	goto Z
bb:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cR {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cR + 1
bl:
	cS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cS {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cS + 1
bm:
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	cV = b + 32
	w = aO
	cW = 2
	Q = aN
	goto bc
ad:
	if c8 == 0 {
		goto bn
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if e4 != 0 {
		e5 = Fn9665(m, e, d)
		a = m.M
		x = e5
		goto ae
	}
bn:
	e6 = Fn9666(m, e, d)
	a = m.M
	x = e6
	goto ae
be:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		q = x
		goto m
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		q = x
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = x
	goto m
}
func Fn10199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dv, b, a2, dw, ab, a3, aB, a4, aC, a5, dx, dy, aD, a6, aE, a7 int32
	var ac, dz, dA, dB, dC, dD, a8, aF, aG, a9, dE, ba, bb, aH, F, G int32
	var dF, dG, dH, dI, bc, dJ, N, H, dK, dL, bd, be, dM, dN, bf, f int32
	var bg, dO, aI, dP, O, bh, bi, dQ, dR, dS, bj, o, dT, dU, aJ, aK int32
	var bk, bl, bm, bn, P, I, bo, bp, bq, i, br, bs, bt, bu, bv, dV int32
	var dW, dX, dY, bw, bx, by, bz, bA, bB, bC, dZ, d0, d1, d2, bD, bE int32
	var bF, d3, bG, d4, bH, d5, d6, v, bI, ad, d7, d8, bJ, bK, w, bL int32
	var bM, d9, ea, h, bN, bO, bP, eb, bQ, ec, bR, ed, ee, j, J, aL int32
	var ef, bS, eg, bT, eh, ei, x, ej, ek, aM, g, bU, bV, aN, el, bW int32
	var bX, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ae, ex, af, aO int32
	var bY, k, bZ, ey, ez, eA, b0, s, b1, b2, eB, eC, eD, b3, b4, K int32
	var b5, b6, b7, b8, b9, c, ca, cb, cc, cd, ce, cf, eE, aP, eF, Q int32
	var cg, ch, eG, eH, eI, ci, y, cj, ck, cl, eJ, eK, l, aQ, eL, cm int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, ag, cn, eX, aR, eY int32
	var R, co, cp, eZ, e0, e1, cq, n, e2, cr, e3, cs, e4, e5, p, ah int32
	var ct, e6, e7, aS, aT, cu, cv, cw, cx, L, S, cy, cz, ai, cA, cB int32
	var cC, cD, cE, cF, aj, cG, cH, cI, cJ, q, cK, e8, e9, fa, cL, T int32
	var cM, cN, fb, fc, aU, aV, cO, cP, cQ, cR, cS, U, aW, cT, V, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, ak int32
	var al, am, aX, z, A, t, r, B, C, da, db, dc, dd, an, ao, ap int32
	var aq, de, df, W, X, Y, ar, as, at, dg, dh, aY, aZ, a0, d, e int32
	var di, fd, au, a1, av, dj, D, E, dk, dl, u, aw, dm, dn, ax, do int32
	var dp, Z, ay, fe, ff, fg, az, dq, dr, aA, ds, dt, du, aa int32
	var fh int64
	_, _ = dB, fg
	dv = m.G0
	b = dv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a2 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	fh = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	if l3 == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto v
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 38441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27635
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ac+124861, b)
	a = m.M
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto k
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	du = m.G1
	Fn10060(m, du+38412, 143, du+1596)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 38441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 27635
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, ay+124861, b+32)
	a = m.M
	goto d
ao:
	Z = F + 2
	goto c
ap:
	Z = F + 3
	goto c
g:
	dJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[285])))
	dL = m.Env.PyObject_IsInstance(m, H, dK)
	a = m.M
	switch dL + 1 {
	case 0:
		goto w
	case 1:
		goto aq
	default:
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		f = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bd + 1
	f = H
x:
	bg = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[286])))
	aI = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[287])))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aI, dP)
	a = m.M
	if O == 0 {
		goto ar
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		o = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
	o = O
y:
	dT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dU = m.G12
	if dT == dU {
		goto as
	}
	P = o
	I = 0
	bo = b + 84
	bp = -2147483648
at:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	i = Fn10059(m, P, bo, bp)
	a = m.M
	if I == bq {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	bv = 149
	if i != 0 {
		goto au
	}
	d = 0
	e = bv
a:
	di = m.G1
	Fn10060(m, di+38412, e, di+1596)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	au = d
	a1 = fd
	av = 0
av:
	if 1073741823 < a1 {
		D = au
		E = av
		goto m
	}
	dj = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		D = au
		E = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = au
	E = av
m:
	if D == 0 {
		u = E
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		u = E
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		u = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = E
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aw == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax == 0 {
		aa = u
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		aa = u
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		aa = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aa = u
	goto f
A:
	a8 = (2 - l2) & 3
	if a8 == 0 {
		aH = l2
		goto aw
	}
	aF = l2
	aG = b + 64 + l2<<2
	a9 = a8
ax:
	dE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dE == 0 {
		Z = aF
		goto c
	}
	ba = aF + 1
	bb = a9 + -1
	if bb != 0 {
		aF = ba
		aG = aG + 4
		a9 = bb
		goto ax
	}
	aH = ba
aw:
	if uint32(l2+1) < 3 {
		goto g
	}
	F = aH
	G = b + 64 + aH<<2
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if dF == 0 {
		Z = F
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if dG != 0 {
		goto az
	}
	Z = F + 1
	goto c
al:
	dC = m.G1
	dD = Fn10181(m, l3, a3, b+80, b+64, l2, ab, dC+38441)
	a = m.M
	if dD < 0 {
		goto d
	}
	goto A
u:
	if l2 != 2 {
		goto an
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	goto g
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	dx = m.G1
	dy = Fn10181(m, l3, a3, b+80, b+64, l2, ab, dx+38441)
	a = m.M
	if dy < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto A
am:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	goto v
az:
	dH = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dH == 0 {
		goto ao
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if dI == 0 {
		goto ap
	}
	bc = F + 4
	if bc != 2 {
		F = bc
		G = G + 16
		goto ay
	}
	goto g
B:
	d = 0
	e = 149
	goto a
o:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	d = aY
	e = a0
	goto a
C:
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		d = ar
		e = at
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		d = ar
		e = at
		goto a
	}
	aY = ar
	aZ = as
	a0 = at
	goto o
i:
	if X == 0 {
		d = W
		e = Y
		goto a
	}
	ar = W
	as = X
	at = Y
	goto C
D:
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		W = an
		X = ao
		Y = ap
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		W = an
		X = ao
		Y = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	W = an
	X = ao
	Y = ap
	goto i
b:
	da = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if r == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if C == 0 {
		W = z
		X = A
		Y = B
		goto i
	}
	an = z
	ao = A
	ap = B
	aq = C
	goto D
j:
	aX = 0
	z = ak
	A = aX
	t = al
	r = aX
	B = am
	C = aX
	goto b
F:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bC = 0
	if bz != 0 {
		aj = bC
		goto q
	}
	dZ = m.G18
	if N == dZ {
		goto H
	}
	d0 = m.G17
	if N == d0 {
		goto H
	}
	d1 = m.G5
	if N != d1 {
		goto aE
	}
H:
	d2 = m.G18
	bF = base.B2i32(N == d2)
aF:
	if bF != 0 {
		aj = bC
		goto q
	}
	d3 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[288])))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bH == 0 {
		goto aG
	}
	d5 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, f, bG)
	a = m.M
	v = d5
aH:
	if v != 0 {
		goto aI
	}
	d = 0
	e = 151
	goto a
w:
	by = m.G1
	Fn10060(m, by+38412, 148, by+1596)
	a = m.M
	u = 0
	goto h
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[285])))
	bf = Fn10059(m, dN, b+84, -2147483647)
	a = m.M
	if bf == be {
		goto w
	}
	f = bf
	goto x
ar:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aJ
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bj = Fn10063(m, aI)
	a = m.M
	if bj == 0 {
		goto B
	}
	o = bj
	goto y
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bk + 1
aK:
	bl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bl + 1
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	P = aJ
	I = aK
	bo = b + 80
	bp = 1
	goto at
au:
	dV = m.G18
	if i == dV {
		goto J
	}
	dW = m.G17
	if i == dW {
		goto J
	}
	dX = m.G5
	if i != dX {
		goto aM
	}
J:
	dY = m.G18
	bz = base.B2i32(i == dY)
	goto F
aM:
	bw = 0
	bx = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bw <= bx {
		bz = bx
		goto F
	}
	ak = bw
	al = i
	am = 149
	goto j
K:
	c9 = 0
	z = c5
	A = c9
	t = c6
	r = c9
	B = c7
	C = c8
	goto b
L:
	c4 = 0
	z = c4
	A = c3
	t = h
	r = c4
	B = J
	C = j
	goto b
r:
	cK = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	fa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	T = Fn10200(m, b+80, 3, fa+76, cL<<25>>31+int32(uint32(cL)>>2)&7)
	a = m.M
	if T != 0 {
		goto aN
	}
	c5 = c
	c6 = l
	c7 = 156
	c8 = q
	goto K
aO:
	if ah <= 1073741823 {
		goto aP
	}
	d = c
	e = 157
	goto a
q:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if cG <= 1073741823 {
		goto aQ
	}
	D = aj
	E = f
	goto m
aE:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if bE < bD {
		d = bD
		e = bv
		goto a
	}
	bF = bE
	goto aF
aG:
	d6 = m.Env.PyObject_GetAttr(m, f, bG)
	a = m.M
	v = d6
	goto aH
aI:
	bI = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[291])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[292])))
	d8 = m.Env.PyObject_GetOptionalAttr(m, v, d7, b+80)
	a = m.M
	if d8 != 0 {
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bJ {
		w = ad
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bJ + 1
	w = ad
M:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[293])))
	h = m.Env.PyNumber_Add(m, w, ea)
	a = m.M
	if h != 0 {
		goto aS
	}
	bN = 0
	an = bN
	ao = bN
	ap = 152
	aq = w
	goto D
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bK != 0 {
		w = bK
		goto M
	}
	ak = 0
	al = v
	am = 151
	goto j
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	eb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[288])))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bR == 0 {
		goto aT
	}
	ed = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, f, bQ)
	a = m.M
	j = ed
aU:
	J = 153
	aL = 0
	if j == aL {
		ak = aL
		al = h
		am = J
		goto j
	}
	ef = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[288])))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bT == 0 {
		goto aV
	}
	eh = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, f, bS)
	a = m.M
	x = eh
aW:
	if x == 0 {
		c5 = aL
		c6 = h
		c7 = J
		c8 = j
		goto K
	}
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	g = Fn10059(m, ek, b+84, -2147483647)
	a = m.M
	if g != 0 {
		goto aX
	}
	z = aM
	A = 0
	t = h
	r = x
	B = J
	C = j
	goto b
aT:
	ee = m.Env.PyObject_GetAttr(m, f, bQ)
	a = m.M
	j = ee
	goto aU
aV:
	ei = m.Env.PyObject_GetAttr(m, f, bS)
	a = m.M
	x = ei
	goto aW
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	el = m.G27
	if aN != el {
		goto aY
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if bW <= 1073741823 {
		goto aZ
	}
	k = g
s:
	bZ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	eA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = Fn10200(m, b+80, 3, eA+22, b0<<25>>31+int32(uint32(b0)>>2)&7)
	a = m.M
	if s != 0 {
		goto a0
	}
	z = aM
	A = 0
	t = h
	r = k
	B = J
	C = j
	goto b
Q:
	if 1073741823 < aO {
		k = af
		goto s
	}
	bY = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		k = af
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = af
	goto s
aY:
	em = m.G26
	if aN != em {
		goto a1
	}
	en = m.G26
	eo = *(*int32)(unsafe.Add(a, uint32(en)+44))
	ep = m.T0[eo].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ae = ep
R:
	if ae == 0 {
		c3 = g
		goto L
	}
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	af = ae
	aO = ex
	goto Q
aZ:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	af = g
	aO = bX
	goto Q
a1:
	eq = m.G10
	if aN == eq {
		er = m.G10
		es = *(*int32)(unsafe.Add(a, uint32(er)+44))
		et = m.T0[es].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ae = et
		goto R
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[297])))
	ew = m.Env.PyObject_Format(m, g, ev)
	a = m.M
	ae = ew
	goto R
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[298])))
	eD = m.Env.PyObject_GetOptionalAttr(m, j, eC, b+72)
	a = m.M
	if eD != 0 {
		goto a2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b3 + 1
a3:
	K = s
a4:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	b9 = 0
	c = Fn10201(m, h, K, b9)
	a = m.M
	if c != 0 {
		goto a5
	}
	ca = 0
	z = ca
	A = ca
	t = h
	r = K
	B = J
	C = b9
	goto b
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b4 == 0 {
		c3 = s
		goto L
	}
	K = b4
	goto a4
a5:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	cf = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[286])))
	aP = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[299])))
	eF = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aP, eF)
	a = m.M
	if Q == 0 {
		goto a6
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		y = Q
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg + 1
	y = Q
X:
	cj = m.Env.PySequence_Contains(m, y, c)
	a = m.M
	if 0 <= cj {
		goto a7
	}
	ar = c
	as = y
	at = 155
	goto C
a6:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto Y
	}
	eG = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, ch, eH)
	a = m.M
	if eI != 0 {
		goto a8
	}
	d = c
	e = 155
	goto a
Y:
	ci = Fn10063(m, aP)
	a = m.M
	if ci != 0 {
		y = ci
		goto X
	}
	d = c
	e = 155
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	if cj != 1 {
		goto a9
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[300])))
	l = Fn10053(m, eK)
	a = m.M
	if l != 0 {
		goto ba
	}
	d = c
	e = 156
	goto a
a9:
	cn = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[286])))
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[299])))
	eY = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aR, eY)
	a = m.M
	if R == 0 {
		goto bb
	}
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < co {
		n = R
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = co + 1
	n = R
aa:
	e2 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[301])))
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cs == 0 {
		goto bc
	}
	e4 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, n, cr)
	a = m.M
	p = e4
bd:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto aO
	}
	if 1073741823 < ah {
		goto ab
	}
	ct = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	e6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e7 = m.G12
	if e6 == e7 {
		goto be
	}
	L = 0
	S = p
	cy = b + 76
	cz = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	ai = Fn10059(m, S, cy, cz)
	a = m.M
	if L == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	cC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if ai != 0 {
		goto bg
	}
	d = c
	e = 157
	goto a
ba:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = m.G27
	if aQ != eL {
		goto bh
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		q = c
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
	q = c
	goto r
bh:
	eM = m.G26
	if aQ != eM {
		goto bi
	}
	eN = m.G26
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+44))
	eP = m.T0[eO].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ag = eP
ad:
	if ag != 0 {
		q = ag
		goto r
	}
	ak = c
	al = l
	am = 156
	goto j
bi:
	eQ = m.G10
	if aQ == eQ {
		eR = m.G10
		eS = *(*int32)(unsafe.Add(a, uint32(eR)+44))
		eT = m.T0[eS].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ag = eT
		goto ad
	}
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[297])))
	eW = m.Env.PyObject_Format(m, c, eV)
	a = m.M
	ag = eW
	goto ad
bb:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ae
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cp, e0)
	a = m.M
	if e1 != 0 {
		goto bj
	}
	d = c
	e = 157
	goto a
ae:
	cq = Fn10063(m, aR)
	a = m.M
	if cq != 0 {
		n = cq
		goto aa
	}
	d = c
	e = 157
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bc:
	e5 = m.Env.PyObject_GetAttr(m, n, cr)
	a = m.M
	p = e5
	goto bd
be:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cu {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cu + 1
bk:
	cv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cv {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cv + 1
bl:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto af
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	L = aT
	S = aS
	cy = b + 72
	cz = 2
	goto bf
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	aj = c
	goto q
aQ:
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	au = aj
	a1 = cH
	av = f
	goto av
aP:
	cI = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	cJ = 157
	if cI != 0 {
		d = c
		e = cJ
		goto a
	}
	aY = c
	aZ = n
	a0 = cJ
	goto o
aN:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	fb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fc = m.G12
	if fb == fc {
		goto bm
	}
	cS = b + 76
	U = l
	aW = 0
	cT = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	V = Fn10059(m, U, cS, cT)
	a = m.M
	Fn10036(m, aW)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cU {
		goto ai
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cV
	if cV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	cY = 156
	if V == 0 {
		d = c
		e = cY
		goto a
	}
	cZ = 0
	Fn10095(m, V, cZ, cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c0 {
		d = c
		e = cY
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c1
	c2 = 156
	if c1 == 0 {
		aY = c
		aZ = V
		a0 = c2
		goto o
	}
	d = c
	e = c2
	goto a
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cO + 1
bo:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cP {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cP + 1
bp:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cQ {
		goto ak
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	cS = b + 72
	U = aU
	aW = aV
	cT = 2
	goto bn
}
