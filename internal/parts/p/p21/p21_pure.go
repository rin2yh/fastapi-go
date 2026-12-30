//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p20"
	"unsafe"
)

func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cH, b, a2, cI, ak, al, t, a3, ae, a4, am, a5, cJ, az, aA, af int32
	var cK, l, a6, aB, n, j, cL, aC, a7, a8, a9, aD, ba, X, k, o int32
	var aE, bb, bc, p, bd, an, cM, be, bf, bg, aF, ao, cN, Y, aG, bh int32
	var cO, bi, aH, cP, cQ, cR, cS, cT, bj, ap, bk, bl, bm, ag, aI, cU int32
	var cV, Z, aJ, bn, cW, bo, aK, cX, cY, cZ, c0, aL, c1, bp, aM, c2 int32
	var aN, aO, bq, c3, c4, c5, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, aq, ah, aP, c6, c7, aa, aQ, bD, c8, bE, aR, c9, da, db int32
	var dc, dd, r, bF, de, df, bG, dg, aS, dh, di, dj, bH, dk, ab, bI int32
	var dl, dm, dn, bJ, bK, do, ar, bL, dp, dq, bM, dr, bN, ds, bO, dt int32
	var du, s, as, bP, bQ, aT, bR, bS, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, ad, dE, dF, dG, at, dH, bT, bU, dI, bV, bW, dJ, dK, dL, dM int32
	var au, dN, bX, bY, dO, dP, bZ, b0, b1, av, dQ, b2, b3, q, b4, b5 int32
	var dR, b6, aU, dS, dT, ac, aV, b7, dU, b8, aW, dV, dW, dX, dY, aX int32
	var dZ, b9, aY, ca, cb, d0, d1, d2, d3, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, aZ, co, cp, cq, a0, cr, cs, ct int32
	var d4, d5, a1, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, cu, eM, ai int64
	var aj, c, d, e, f, g, h, i, y, J, z, aw, cv, A, K, cw int64
	var B, L, u, C, ax, N, ay, cx, D, O, cy, E, P, v, Q, F int64
	var R, G, S, w, T, H, U, I, V, x, W, eN, eO, eP, eQ, eR int64
	var eS, cz, cA, cB, cC, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, cD, cE, cF, cG, fb, fc, fd, fe int64
	_, _ = c2, do
	cH = m.G0
	b = cH - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d5
	a2 = l1 + 16
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = base.I32_wrap_i64(int64(uint64(a1) >> 32))
	t = b + 312
	a3 = b + 284
	ae = b + 304
	a4 = b + 212
	am = b + 76
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	a6 = base.I32_wrap_i64(a1)
g:
	Fn2000(m, b+64, b+48)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == -2 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aB == -1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	cL = *(*int32)(unsafe.Add(a, uint32(am)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cL
	d6 = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d8
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if cq == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a0 == 0 {
		goto c
	}
	cr = a0 << 3
	if cr+a0 == -17 {
		goto c
	}
	cs = cq
	ct = cr
K:
	m.Env.Free(m, cs-ct+-8)
	a = m.M
c:
	Fn1973(m, l1)
	a = m.M
	m.G0 = b + 368
	return
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	Fn1967(m, b+296, b+104, 1, 0)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+308))
	k = *(*int32)(unsafe.Add(a, uint32(b)+304))
	o = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aE == -1 {
		goto L
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eb
	if aE != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	bb = X * 72
	bc = k + bb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	if X == 0 {
		aM = k
		goto m
	}
	p = k
	bd = bb
N:
	an = *(*int32)(unsafe.Add(a, uint32(p+56)))
	if an == -2 {
		goto O
	}
	ec = *(*int64)(unsafe.Add(a, uint32(p+60)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = ec
	cM = *(*int32)(unsafe.Add(a, uint32(p+68)))
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an
	ed = *(*int64)(unsafe.Add(a, uint32(p)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ej
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = be + 1
P:
	Fn1314(m, b+224, j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if an == -1 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aF != an {
		goto r
	}
	ao = b + 208
	cN = m.G0
	Y = cN - 16
	m.G0 = Y
	aG = 4
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	cO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bi = bh << 1
	if uint32(aG) < uint32(bi) {
		goto R
	}
	aH = aG
S:
	Fn259(m, Y+aG, bh, cO, aH, 8, 16)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if cP != 1 {
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn257(m, cQ, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a9 == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD == 0 {
		goto c
	}
	ba = aD << 3
	if ba+aD == -17 {
		goto c
	}
	cs = a9
	ct = ba
	goto K
t:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
a:
	if o == -2 {
		goto U
	}
	if 4294967293 < uint32(o+-1) {
		goto j
	}
	m.Env.Free(m, k)
	a = m.M
j:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto g
	}
	goto t
d:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
k:
	if 4294967293 < uint32(o+-1) {
		goto d
	}
	m.Env.Free(m, k)
	a = m.M
	goto d
V:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
w:
	switch cK {
	default:
	case 1:
		goto W
	case 2:
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if de != 0 {
		goto X
	}
	df = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[0])))
	if bG != 0 {
		aS = bG
		goto Y
	}
	dg = Fn267(m)
	a = m.M
	aS = dg
Y:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(aS)))
	bH = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	if bH != 0 {
		ab = bH
		goto Z
	}
	dk = Fn268(m)
	a = m.M
	ab = dk
Z:
	bI = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dm = m.T0[dl].(func(*base.Module, int32) int32)(m, dj)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cu
	eM = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eM
	ai = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	aj = ai ^ base.I64_extend_i32_u(dm)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	y = -6364136223846793006
	J = (aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))) * y
	z = 3278503208170049880
	aw = J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64)))) ^ aj*z
	cv = *(*int64)(unsafe.Add(a, uint32(ab)+56))
	A = aw ^ cv
	K = (A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))) * y
	cw = *(*int64)(unsafe.Add(a, uint32(ab)+32))
	B = A*z ^ (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) ^ cw
	L = (B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))) * y
	u = L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64)))) ^ B*z
	C = *(*int64)(unsafe.Add(a, uint32(ab)))
	ax = C ^ -1
	N = (u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))) * ax
	ay = C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_rotl(N<<(uint(c)%64)|N&d<<(uint(e)%64)|(N&f<<(uint(g)%64)|N&h<<(uint(i)%64))|(int64(uint64(N)>>(uint(i)%64))&h|int64(uint64(N)>>(uint(g)%64))&f|(int64(uint64(N)>>(uint(e)%64))&d|int64(uint64(N)>>(uint(c)%64))))^u*ay, u)
	cx = *(*int64)(unsafe.Add(a, uint32(ab)+48))
	D = aw ^ cx
	O = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * y
	cy = *(*int64)(unsafe.Add(a, uint32(ab)+40))
	E = D*z ^ (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) ^ cy
	P = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * y
	v = P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64)))) ^ E*z
	Q = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * ax
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_rotl(Q<<(uint(c)%64)|Q&d<<(uint(e)%64)|(Q&f<<(uint(g)%64)|Q&h<<(uint(i)%64))|(int64(uint64(Q)>>(uint(i)%64))&h|int64(uint64(Q)>>(uint(g)%64))&f|(int64(uint64(Q)>>(uint(e)%64))&d|int64(uint64(Q)>>(uint(c)%64))))^v*ay, v)
	F = aw ^ cy
	R = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * y
	G = cv ^ (F*z ^ (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))))
	S = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * y
	w = S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64)))) ^ G*z
	T = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = base.I64_rotl(T<<(uint(c)%64)|T&d<<(uint(e)%64)|(T&f<<(uint(g)%64)|T&h<<(uint(i)%64))|(int64(uint64(T)>>(uint(i)%64))&h|int64(uint64(T)>>(uint(g)%64))&f|(int64(uint64(T)>>(uint(e)%64))&d|int64(uint64(T)>>(uint(c)%64))))^w*ay, w)
	H = aw ^ cw
	U = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * y
	I = cx ^ (H*z ^ (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))))
	V = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * y
	x = V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64)))) ^ I*z
	W = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * ax
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_rotl(W<<(uint(c)%64)|W&d<<(uint(e)%64)|(W&f<<(uint(g)%64)|W&h<<(uint(i)%64))|(int64(uint64(W)>>(uint(i)%64))&h|int64(uint64(W)>>(uint(g)%64))&f|(int64(uint64(W)>>(uint(e)%64))&d|int64(uint64(W)>>(uint(c)%64))))^x*ay, x)
	dn = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dn != 0 {
		goto aa
	}
	bJ = 0
ab:
	bK = ak - bJ
	if uint32(bK) <= uint32(base.I32_wrap_i64(cu)) {
		goto ac
	}
	do = Fn1969(m, b+296, bK, t)
	a = m.M
ac:
	if ak == 0 {
		goto ad
	}
	ar = cI + 64
	bL = ak
ae:
	dp = *(*int32)(unsafe.Add(a, uint32(ar+-4)))
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	Fn1960(m, b+296, dp, dq)
	a = m.M
	bM = bL + -1
	if bM != 0 {
		ar = ar + 76
		bL = bM
		goto ae
	}
ad:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
X:
	dr = Fn1968(m, b, by, bx)
	a = m.M
	if dr != 0 {
		goto a
	}
	if o != -2 {
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bN {
		s = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
	s = k
n:
	if aA == 0 {
		goto ag
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if az == -1 {
		goto ah
	}
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
ai:
	Fn1314(m, b+296, j)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aT = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if az != bR {
		ad = aT
		goto i
	}
	switch az {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dy != al {
		ad = aT
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dA = m.Env.Memcmp(m, a6, dz, al)
	a = m.M
	ad = base.B2i32(dA == 0)
i:
	switch bR {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
e:
	if ad == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(af)+37)) = uint8(cJ)
	Fn1891(m, b+152, aA, b+108, af)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch dI + 1 {
	case 0:
		goto y
	case 1:
		goto an
	default:
	}
ao:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	if o != -2 {
		goto k
	}
	goto h
f:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto A
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto g
	}
	goto t
L:
	c2 = base.B2i32(o != -2)
	if o != -2 {
		goto ap
	}
	Fn1265(m, b+296, k)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+304))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bq == -1 {
		goto aq
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ey
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = bq
	goto h
M:
	et = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ev
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	goto d
ar:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aM
	Fn1887(m, b+136)
	a = m.M
	goto f
O:
	aM = p + 72
	goto m
as:
	aM = bc
	goto m
B:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bk
	bl = b + 296
	bm = 72
	base.MemoryCopy(m, bl, b+152, bm)
	Fn981(m, t)
	a = m.M
	ag = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(t))) = es
	base.MemoryCopy(m, b+224, bl, bm)
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if aI != cU {
		goto C
	}
	cV = m.G0
	Z = cV - 16
	m.G0 = Z
	aJ = 4
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bo = bn << 1
	if uint32(aJ) < uint32(bo) {
		goto at
	}
	aK = aJ
au:
	Fn259(m, Z+aJ, bn, cW, aK, 8, 72)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if cX != 1 {
		goto av
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn257(m, cY, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ap = m.Env.Malloc(m, int32(48))
	a = m.M
	if ap == 0 {
		goto ar
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(ap))) = en
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 3
	bk = 1
	goto B
r:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bj = cT + aF<<4
	ek = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(bj))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = el
	bk = aF + 1
	goto B
R:
	aH = bi
	goto S
T:
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aH
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cS
	m.G0 = Y + 16
	goto r
C:
	aL = 72
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, c1+aI*aL, b+224, aL)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aI + 1
	bp = bd + -72
	if bp != 0 {
		p = p + aL
		bd = bp
		goto N
	}
	goto as
at:
	aK = bo
	goto au
av:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c0
	m.G0 = Z + 16
	goto C
aq:
	c5 = Fn1968(m, a2, aO, aN)
	a = m.M
	if c5 == 0 {
		bx = aN
		by = aO
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto f
ap:
	c4 = Fn1968(m, a2, k, X)
	a = m.M
	if c4 == 0 {
		bx = X
		by = k
		goto w
	}
	if 4294967293 < uint32(o+-1) {
		goto f
	}
	m.Env.Free(m, k)
	a = m.M
	goto f
W:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bz + 1
aw:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bA + 1
ax:
	Fn1314(m, b+224, j)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto D
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	aq = m.Env.Malloc(m, int32(48))
	a = m.M
	if aq == 0 {
		goto V
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(aq))) = eA
	ah = m.G1
	eB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(ae))) = eF
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if aP != c6 {
		goto E
	}
	c7 = m.G0
	aa = c7 - 16
	m.G0 = aa
	aQ = 4
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = bD << 1
	if uint32(aQ) < uint32(bE) {
		goto ay
	}
	aR = aQ
az:
	Fn259(m, aa+aQ, bD, c8, aR, 8, 72)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if c9 != 1 {
		goto aA
	}
	da = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	db = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn257(m, da, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	r = dd + aP*72
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	eG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = eL
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bF
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP + bF
	goto a
ay:
	aR = bE
	goto az
aA:
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dc
	m.G0 = aa + 16
	goto E
aa:
	bJ = int32(uint32(ak) >> 1)
	goto ab
af:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if ds == 0 {
		goto aB
	}
	bO = m.Env.PyUnicode_FromStringAndSize(m, k, X)
	a = m.M
	if bO != 0 {
		s = bO
		goto n
	}
	dt = m.G1
	Fn167(m, dt+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	du = Fn1970(m, k, X)
	a = m.M
	s = du
	goto n
y:
	d0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn547(m, b+296, d0, s, d1)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if d2 == 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = cG
	fb = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = cF
	fc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = cE
	fd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = cD
	fe = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fe
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d3
	if o != -2 {
		goto k
	}
	goto h
z:
	if o == -2 {
		goto h
	}
	goto k
F:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
an:
	Fn1268(m, b+152|4)
	a = m.M
	goto F
aC:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	b2 = b1 * 72
	b3 = av + b2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b3
	if b1 == 0 {
		aY = av
		goto o
	}
	q = av
	b4 = b2
aD:
	b5 = *(*int32)(unsafe.Add(a, uint32(q+56)))
	if b5 == -2 {
		goto aE
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(q+60)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = e3
	dR = *(*int32)(unsafe.Add(a, uint32(q+68)))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b5
	e4 = *(*int64)(unsafe.Add(a, uint32(q)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fa
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b6 + 1
aF:
	Fn1971(m, b+296, b+224, j)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aU != dS {
		goto G
	}
	dT = m.G0
	ac = dT - 16
	m.G0 = ac
	aV = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	dU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b8 = b7 << 1
	if uint32(aV) < uint32(b8) {
		goto aG
	}
	aW = aV
aH:
	Fn259(m, ac+aV, b7, dU, aW, 8, 72)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if dV != 1 {
		goto aI
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn257(m, dW, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+37)) = uint8(dO)
	Fn1891(m, b+152, aA, b+108, af)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch dP + 1 {
	case 0:
		goto y
	case 1:
		goto aC
	default:
		goto ao
	}
ah:
	if 1073741823 < as {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
aJ:
	Fn1314(m, b+296, j)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto H
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	switch dJ {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
		goto b
	}
aj:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dB != al {
		ad = aT
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dD = m.Env.Memcmp(m, a6, dC, al)
	a = m.M
	ad = base.B2i32(dD == 0)
	goto i
ak:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	ad = base.B2i32(a1 == eX)
	goto i
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bS + 1
aM:
	dv = *(*int32)(unsafe.Add(a, uint32(a5)))
	Fn547(m, b+296, dv, s, n)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dw == 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = cC
	eT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = cB
	eU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = cA
	eV = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = cz
	eW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eW
	dx = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dx
	if o != -2 {
		goto k
	}
	goto h
am:
	dG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[14])))
	if 0 < dH {
		goto aN
	}
	Fn224(m, at)
	a = m.M
	goto e
al:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dE == 0 {
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+304))
	m.Env.Free(m, dF)
	a = m.M
	goto e
aN:
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bT {
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bU
	if bU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto e
aL:
	dM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[14])))
	if 0 < dN {
		goto aO
	}
	Fn224(m, au)
	a = m.M
	goto b
aK:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dK == 0 {
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+304))
	m.Env.Free(m, dL)
	a = m.M
	goto b
aO:
	bX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bX {
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bY
	if bY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	Fn1887(m, b+112)
	a = m.M
	goto F
aE:
	aY = q + 72
	goto o
aP:
	aY = b3
	goto o
G:
	aX = 72
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, dZ+aU*aX, b+296, aX)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aU + 1
	b9 = b4 + -72
	if b9 != 0 {
		q = q + aX
		b4 = b9
		goto aD
	}
	goto aP
aG:
	aW = b8
	goto aH
aI:
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dY
	m.G0 = ac + 16
	goto G
U:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto j
}
func Fn2768(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, eo, b, co, ep, aS, aT, ab, aU, ax, ac, eq, aV, aW, ad, aX int32
	var ay, ae, er, az, aY, af, aA, aB, L, es, et, eu, ev, ew, bo, cp int32
	var bp, ex, ey, bq, aZ, cq, ez, am, br, cr, cs, bs, eA, ag, eB, ct int32
	var eC, bt, eD, eE, eF, cu, eG, ah, cv, eH, eI, cw, eJ, bu, bv, j int32
	var eK, an, cx, bw, q, eL, k, cy, a0, eM, a1, eN, ao, eO, cz, bx int32
	var cA, cB, aC, cC, eP, cD, eQ, eR, cE, aD, a2, cF, by, bz, eS, bA int32
	var cG, cH, bB, cI, eT, eU, eV, eW, cJ, cK, eX, bC, l, eY, y, bD int32
	var ap, cL, aq, cM, bE, N, cN, bF, eZ, e0, cO, bG, bH, cP, cQ, a3 int32
	var cR, e1, cS, e2, e3, a4, bI, bJ, e4, bK, cT, cU, bL, cV, e5, e6 int32
	var e7, e8, cW, cX, e9, bM, cY, fa, fb, fc, cZ, fd, fe, c0, ff, fg int32
	var fh, c1, fi, fj, fk, fl, c2, fm, fn, c3, c4, c5, fo, fp, c6, a5 int32
	var a6, a7, a8, a9, c7, c8, aE, aF, aG, aH, aI, c9, da, bN, db, bO int32
	var dc, bP, bQ, dd, bR, de, df, bS, dg, dh, di, fq, fr, dj, dk, fs int32
	var ba, bT, dl, dm, dn, r, n, s, t, u, bU, do, bV, bW, bX, dp int32
	var dq, bY, dr, ds, bZ, dt, du, dv, ft, fu, dw, dx, fv, fw, dy, dz int32
	var fx, dA, dB, dC, fy, fz, fA, b0, dD, fB, z, bb, dE, fC, b1, fD int32
	var dF, fE, fF, b2, dG, dH, fG, b3, dI, dJ, dK, ar, as, dL, at, dM int32
	var b4, bc, dN, aJ, aK, dO, b5, dP, dQ, fH, fI, fJ, dR, fK, dS, dT int32
	var fL, dU, bd, dV, fM, b6, fN, fO, fP, dW, b7, dX, fQ, b8, dY, ai int32
	var aj, ak, be, au, bf, fR, fS, fT, bg, fU, dZ, fV, o, fW, fX, b9 int32
	var fY, fZ, f0, d0, f1, f2, ca, cb, f3, cc, f4, cd, f5, ce, f6, d1 int32
	var d2, av, aw, cf, d3, f7, cg, f8, ch, f9, d4, d5, aL, aM, ci, d6 int32
	var ga, cj, gb, ck, gc, d7, d8, aN, aO int32
	var d9, ea, gd, ge, aP, aQ, c, d, e, f, g, h, i, A, O, B int64
	var bh, eb, C, P, ec, D, Q, v, E, bi, R, bj, ed, F, S, ee int64
	var G, T, w, U, H, V, I, W, x, X, J, Y, K, Z, p, aa int64
	var gf, gg, gh, gi, gj, gk, gl, gm, bk, ef, eg, gn, gp, gq, gr, aR int64
	var eh, ei, ej, gs, cl, gt, ek, el, bl, cm, gu, cn, gv, em, en, bm int64
	var gw, gx, bn, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM int64
	_, _, _, _, _, _ = eq, er, es, f6, f9, gc
	al = 0
	d9 = 0
	eo = m.G0
	b = eo - 192
	m.G0 = b
	co = l2 & 255
	switch co + -91 {
	case 0:
		goto I
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto J
	case 11:
		goto K
	case 19:
		goto L
	case 25:
		goto M
	case 32:
		goto N
	default:
	}
	if co == 34 {
		goto O
	}
J:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2926(m, l0, l1+12, l2, ep)
	a = m.M
a:
	m.G0 = b + 192
	return
i:
	if uint32(ab) < uint32(ac) {
		goto P
	}
	ci = ab
Q:
	if uint32(ac) <= uint32(ab) {
		goto q
	}
	d6 = 10
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ab))))
	if ga != 117 {
		aN = d6
		aO = ab
		goto f
	}
	cj = aS + 2
	if uint32(ac) <= uint32(cj) {
		goto q
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aU+cj))))
	if gb != 108 {
		aN = d6
		aO = cj
		goto f
	}
	if uint32(ac) <= uint32(ax) {
		aN = 6
		aO = ci
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ax))))
	gc = base.B2i32(ck == 108)
	if ck == 108 {
		goto R
	}
	d7 = 10
S:
	if ck == 108 {
		goto T
	}
	d8 = ax
U:
	aN = d7
	aO = d8
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
j:
	if uint32(ad) < uint32(ae) {
		goto V
	}
	cf = ad
W:
	if uint32(ae) <= uint32(ad) {
		goto r
	}
	d3 = 10
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ad))))
	if f7 != 114 {
		aL = d3
		aM = ad
		goto g
	}
	cg = aV + 2
	if uint32(ae) <= uint32(cg) {
		goto r
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cg))))
	if f8 != 117 {
		aL = d3
		aM = cg
		goto g
	}
	if uint32(ae) <= uint32(ay) {
		aL = 6
		aM = cf
		goto g
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ay))))
	f9 = base.B2i32(ch == 101)
	if ch == 101 {
		goto X
	}
	d4 = 10
Y:
	if ch == 101 {
		goto Z
	}
	d5 = ay
aa:
	aL = d4
	aM = d5
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	goto a
k:
	if uint32(af) < uint32(L) {
		goto ab
	}
	ca = af
ac:
	if uint32(L) <= uint32(af) {
		goto l
	}
	cb = 10
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+af))))
	if f3 != 97 {
		av = cb
		aw = af
		goto e
	}
	cc = az + 2
	if uint32(L) <= uint32(cc) {
		goto l
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cc))))
	if f4 != 108 {
		av = cb
		aw = cc
		goto e
	}
	cd = az + 3
	if uint32(L) <= uint32(cd) {
		goto l
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cd))))
	if f5 != 115 {
		av = cb
		aw = cd
		goto e
	}
	if uint32(L) <= uint32(aB) {
		av = 6
		aw = ca
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aB))))
	f6 = base.B2i32(ce == 101)
	if ce == 101 {
		goto ad
	}
	d1 = 10
ae:
	if ce == 101 {
		goto af
	}
	d2 = aB
ag:
	av = d1
	aw = d2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	goto a
s:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gM
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d0
	f2 = Fn2929(m, l1+24, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f2
	goto a
t:
	if br != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = am + 1
	fx = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fx
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	goto a
b:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bU == 0 {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if do == 0 {
		goto ai
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gu = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = bV
	bX = bV + 8
	dp = do
	cn = (gu ^ -1) & -9187201950435737472
aj:
	if cn != 0 {
		bZ = bW
		dt = bX
		bm = cn
		goto ak
	}
	dq = bW
	bY = bX
al:
	dr = bY + 8
	ds = dq + -96
	gv = *(*int64)(unsafe.Add(a, uint32(bY)))
	em = -9187201950435737472
	en = gv & em
	if en == em {
		dq = ds
		bY = dr
		goto al
	}
	bZ = ds
	dt = dr
	bm = en ^ -9187201950435737472
ak:
	du = 0
	dv = bZ + (du-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bm)))>>3))*12
	ft = *(*int32)(unsafe.Add(a, uint32(dv+-12)))
	if ft == du {
		goto am
	}
	fu = *(*int32)(unsafe.Add(a, uint32(dv+-8)))
	m.Env.Free(m, fu)
	a = m.M
am:
	dw = dp + -1
	if dw != 0 {
		bW = bZ
		bX = dt
		dp = dw
		cn = (bm + -1) & bm
		goto aj
	}
ai:
	dx = bU * 12 & -8
	if dx+bU == -25 {
		goto u
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.Env.Free(m, fv-dx+-16)
	a = m.M
u:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fw == 0 {
		goto v
	}
	if 9 < uint32(n) {
		goto v
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto a
w:
	r = dl
	n = dm
	s = dn
	t = base.I32_wrap_i64(int64(uint64(cm) >> 32))
	u = base.I32_wrap_i64(cm)
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ba
	dl = ba
	cm = p
	dm = bT
	dn = al
	goto w
an:
	ba = an
	bT = 17
	goto m
n:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bN == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if db == 0 {
		goto ao
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gs = *(*int64)(unsafe.Add(a, uint32(bO)))
	dc = db
	bP = bO
	bQ = bO + 8
	cl = (gs ^ -1) & -9187201950435737472
ap:
	if cl != 0 {
		bS = bP
		dg = bQ
		bl = cl
		goto aq
	}
	dd = bP
	bR = bQ
ar:
	de = bR + 8
	df = dd + -96
	gt = *(*int64)(unsafe.Add(a, uint32(bR)))
	ek = -9187201950435737472
	el = gt & ek
	if el == ek {
		dd = df
		bR = de
		goto ar
	}
	bS = df
	dg = de
	bl = el ^ -9187201950435737472
aq:
	dh = 0
	di = bS + (dh-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bl)))>>3))*12
	fq = *(*int32)(unsafe.Add(a, uint32(di+-12)))
	if fq == dh {
		goto as
	}
	fr = *(*int32)(unsafe.Add(a, uint32(di+-8)))
	m.Env.Free(m, fr)
	a = m.M
as:
	dj = dc + -1
	if dj != 0 {
		dc = dj
		bP = bS
		bQ = dg
		cl = (bl + -1) & bl
		goto ap
	}
ao:
	dk = bN * 12 & -8
	if dk+bN == -25 {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.Env.Free(m, fs-dk+-16)
	a = m.M
	goto h
x:
	if cx != 125 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	goto n
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c9 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = da
	if da != 0 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	r = aE
	n = aF
	s = aG
	t = aH
	u = aI
	goto b
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c7 {
		r = a5
		n = a6
		s = a7
		t = a8
		u = a9
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = c8
	if c8 != 0 {
		r = a5
		n = a6
		s = a7
		t = a8
		u = a9
		goto b
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	r = a5
	n = a6
	s = a7
	t = a8
	u = a9
	goto b
z:
	a5 = c6
	a6 = 6
	a7 = a3
	a8 = aD
	a9 = al
	goto y
at:
	fp = m.G1
	Fn167(m, fp+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	fo = m.G1
	Fn167(m, fo+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	c4 = 0
	c5 = m.Env.PyList_New(m, c4)
	a = m.M
	if c5 == c4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	goto a
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = bp
	goto a
ax:
	fk = *(*int32)(unsafe.Add(a, uint32(aA+af)))
	if fk != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aY
	fl = m.G31
	c2 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < c2 {
		goto ay
	}
	fm = m.G31
	*(*int32)(unsafe.Add(a, uint32(fm))) = c2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fn = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fn
	goto a
az:
	c0 = aX + ad
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c0+2))))
	if ff|fg<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aW
	fh = m.G19
	c1 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < c1 {
		goto aA
	}
	fi = m.G19
	*(*int32)(unsafe.Add(a, uint32(fi))) = c1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fj = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fj
	goto a
aB:
	cY = aU + ab
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cY+2))))
	if fa|fb<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT
	fc = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < cZ {
		goto aC
	}
	fd = m.G15
	*(*int32)(unsafe.Add(a, uint32(fd))) = cZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fe = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fe
	goto a
N:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto au
	}
	eB = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[0])))
	if ct != 0 {
		bt = ct
		goto aD
	}
	eC = Fn267(m)
	a = m.M
	bt = eC
aD:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(bt)))
	cu = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	if cu != 0 {
		ah = cu
		goto aE
	}
	eG = Fn268(m)
	a = m.M
	ah = eG
aE:
	cv = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	eI = m.T0[eH].(func(*base.Module, int32) int32)(m, eF)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ge
	aP = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	aQ = aP ^ base.I64_extend_i32_u(eI)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	O = (aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	bh = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64)))) ^ aQ*B
	eb = *(*int64)(unsafe.Add(a, uint32(ah)+56))
	C = bh ^ eb
	P = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	ec = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	D = C*B ^ (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) ^ ec
	Q = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	v = Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64)))) ^ D*B
	E = *(*int64)(unsafe.Add(a, uint32(ah)))
	bi = E ^ -1
	R = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bi
	bj = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(R<<(uint(c)%64)|R&d<<(uint(e)%64)|(R&f<<(uint(g)%64)|R&h<<(uint(i)%64))|(int64(uint64(R)>>(uint(i)%64))&h|int64(uint64(R)>>(uint(g)%64))&f|(int64(uint64(R)>>(uint(e)%64))&d|int64(uint64(R)>>(uint(c)%64))))^v*bj, v)
	ed = *(*int64)(unsafe.Add(a, uint32(ah)+48))
	F = bh ^ ed
	S = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	ee = *(*int64)(unsafe.Add(a, uint32(ah)+40))
	G = F*B ^ (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))) ^ ee
	T = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	w = T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64)))) ^ G*B
	U = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(U<<(uint(c)%64)|U&d<<(uint(e)%64)|(U&f<<(uint(g)%64)|U&h<<(uint(i)%64))|(int64(uint64(U)>>(uint(i)%64))&h|int64(uint64(U)>>(uint(g)%64))&f|(int64(uint64(U)>>(uint(e)%64))&d|int64(uint64(U)>>(uint(c)%64))))^w*bj, w)
	H = bh ^ ee
	V = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	I = eb ^ (H*B ^ (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))))
	W = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	x = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ I*B
	X = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(X<<(uint(c)%64)|X&d<<(uint(e)%64)|(X&f<<(uint(g)%64)|X&h<<(uint(i)%64))|(int64(uint64(X)>>(uint(i)%64))&h|int64(uint64(X)>>(uint(g)%64))&f|(int64(uint64(X)>>(uint(e)%64))&d|int64(uint64(X)>>(uint(c)%64))))^x*bj, x)
	J = bh ^ ec
	Y = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	K = ed ^ (J*B ^ (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))))
	Z = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * A
	p = Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64)))) ^ K*B
	aa = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(aa<<(uint(c)%64)|aa&d<<(uint(e)%64)|(aa&f<<(uint(g)%64)|aa&h<<(uint(i)%64))|(int64(uint64(aa)>>(uint(i)%64))&h|int64(uint64(aa)>>(uint(g)%64))&f|(int64(uint64(aa)>>(uint(e)%64))&d|int64(uint64(aa)>>(uint(c)%64))))^p*bj, p)
	cw = 4
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bu = eJ + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) <= uint32(bu) {
		ba = bu
		bT = cw
		goto m
	}
	j = l1 + 12
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	an = bu
aF:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(eK+an))))
	bw = cx + -9
	if 25 < uint32(bw) {
		goto x
	}
	if int32(1)<<(uint(bw)%32)&8388627 != 0 {
		goto aG
	}
	if bw != 25 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	q = b + 64
	eL = m.G0
	k = eL - 48
	m.G0 = k
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cy, a0, eM, l1, 0)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gg
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if eN != 1 {
		goto aH
	}
	gh = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gi
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a1
A:
	m.G0 = k + 48
	cB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cC != -1 {
		dl = cB
		cm = bk
		dm = cC
		dn = aC
		goto w
	}
	if aC == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bk
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+64, b+128, base.I32_wrap_i64(bk), base.I32_wrap_i64(int64(uint64(bk)>>32)), eP)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cD == -1 {
		goto aI
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+72))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = eQ
	n = cD
	s = eR
	t = base.I32_wrap_i64(int64(uint64(ef) >> 32))
	u = base.I32_wrap_i64(ef)
	goto b
I:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = ey + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aZ) <= uint32(bq) {
		bs = bq
		goto aJ
	}
	cq = b + 116
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = bq
aK:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ez+am))))
	cr = br + -9
	if 23 < uint32(cr) {
		goto t
	}
	if int32(1)<<(uint(cr)%32)&8388627 == 0 {
		goto t
	}
	cs = am + 1
	if aZ != cs {
		am = cs
		goto aK
	}
	bs = aZ
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eA != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
O:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+128, et, eu, ev, l1, base.B2i32(ew == 2))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ex != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	d0 = cp
	goto s
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = az + 5
	af = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = az + 4
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = base.B2i32(uint32(L) <= uint32(aB))
	if uint32(L) <= uint32(aB) {
		goto k
	}
	if uint32(af) <= uint32(aY) {
		goto ax
	}
	goto k
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = aV + 4
	ad = aV + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aV + 3
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	er = base.B2i32(uint32(ae) <= uint32(ay))
	if uint32(ae) <= uint32(ay) {
		goto j
	}
	if uint32(ad) <= uint32(aW) {
		goto az
	}
	goto j
L:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = aS + 4
	ab = aS + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = aS + 3
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eq = base.B2i32(uint32(ac) <= uint32(ax))
	if uint32(ac) <= uint32(ax) {
		goto i
	}
	if uint32(ab) <= uint32(aT) {
		goto aB
	}
	goto i
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if bp != -1 {
		goto aw
	}
	d0 = bo
	goto s
aI:
	aD = l1 + 24
	a2 = Fn2929(m, aD, b+176)
	a = m.M
	cF = 6
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(by) < uint32(bz) {
		goto aM
	}
	aE = by
	aF = cF
	aG = aC
	aH = aD
	aI = al
	goto o
aN:
	ba = bv
	bT = cw
	goto m
aG:
	cE = an + 1
	if bv != cE {
		an = cE
		goto aF
	}
	goto aN
aH:
	gj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gk
	if uint32(a0) <= uint32(a1) {
		bx = a1
		goto B
	}
	ao = a1
aO:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cy+ao))))
	switch eO + -9 {
	case 0, 1, 4, 23:
		goto aP
	default:
	case 49:
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cA = ao
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cA
	goto A
aQ:
	gl = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gm
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao + 1
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cA = bx
	goto aR
aS:
	bx = a0
	goto B
aP:
	cz = ao + 1
	if a0 != cz {
		ao = cz
		goto aO
	}
	goto aS
aM:
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = by
aT:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(eS+bA))))
	cH = cG + -9
	if 23 < uint32(cH) {
		goto aU
	}
	if int32(1)<<(uint(cH)%32)&8388627 != 0 {
		goto aV
	}
aU:
	bB = b + 64
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cI == 0 {
		goto aW
	}
	eT = cI + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eT)
	Fn2910(m, bB, l1, cG)
	a = m.M
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eV = eU + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eV)
aX:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cK != -1 {
		eg = *(*int64)(unsafe.Add(a, uint32(b)+72))
		eX = *(*int32)(unsafe.Add(a, uint32(b)+80))
		aE = eX
		aF = cK
		aG = cJ
		aH = base.I32_wrap_i64(int64(uint64(eg) >> 32))
		aI = base.I32_wrap_i64(eg)
		goto o
	}
	Fn2931(m, ag, a2, cJ)
	a = m.M
aY:
	l = b + 64
	eY = m.G0
	y = eY - 32
	m.G0 = y
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ap) <= uint32(bD) {
		cP = bD
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = bD
aZ:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL+aq))))
	switch cM + -9 {
	case 0, 1, 4, 23:
		goto a0
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a1
	case 35:
		goto a2
	default:
	}
	if cM == 125 {
		goto a3
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = y + 32
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cR == -1 {
		goto a4
	}
	r = cQ
	n = cR
	s = a3
	t = base.I32_wrap_i64(int64(uint64(aR) >> 32))
	u = base.I32_wrap_i64(aR)
	goto b
a5:
	aE = bz
	aF = cF
	aG = aC
	aH = aD
	aI = al
	goto o
aV:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aT
	}
	goto a5
aW:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = eW
	goto aX
D:
	if cN == 125 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a7:
	cP = ap
	goto C
a0:
	bH = aq + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if ap != bH {
		aq = bH
		goto aZ
	}
	goto a7
a3:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq + 1
	goto c
a2:
	bE = aq + 1
	if uint32(ap) <= uint32(bE) {
		bG = bE
		goto E
	}
	N = bE
a8:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cL+N))))
	bF = cN + -9
	if 25 < uint32(bF) {
		goto D
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto a9
	}
	if bF != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	Fn2928(m, y+12, j, l1)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if eZ != -1 {
		e0 = *(*int32)(unsafe.Add(a, uint32(y)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = e0
		gn = *(*int64)(unsafe.Add(a, uint32(y)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(y)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gp
		goto c
	}
	gq = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
ba:
	bG = ap
	goto E
a9:
	cO = N + 1
	if uint32(cO) < uint32(ap) {
		N = cO
		goto a8
	}
	goto ba
a6:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
a4:
	if a3 == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aR
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+64, b+128, base.I32_wrap_i64(aR), base.I32_wrap_i64(int64(uint64(aR)>>32)), e1)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cS != -1 {
		eh = *(*int64)(unsafe.Add(a, uint32(b)+72))
		e2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		e3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
		r = e2
		n = cS
		s = e3
		t = base.I32_wrap_i64(int64(uint64(eh) >> 32))
		u = base.I32_wrap_i64(eh)
		goto b
	}
	a4 = Fn2929(m, aD, b+24)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(bI) < uint32(bJ)) {
		c6 = bI
		goto z
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = bI
bb:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e4+bK))))
	cU = cT + -9
	if 23 < uint32(cU) {
		goto bc
	}
	if int32(1)<<(uint(cU)%32)&8388627 != 0 {
		goto bd
	}
bc:
	bL = b + 64
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cV == 0 {
		goto be
	}
	e5 = cV + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e5)
	Fn2910(m, bL, l1, cT)
	a = m.M
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e7 = e6 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e7)
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cX != -1 {
		ei = *(*int64)(unsafe.Add(a, uint32(b)+72))
		e9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		a5 = e9
		a6 = cX
		a7 = cW
		a8 = base.I32_wrap_i64(int64(uint64(ei) >> 32))
		a9 = base.I32_wrap_i64(ei)
		goto y
	}
	Fn2931(m, ag, a4, cW)
	a = m.M
	goto aY
bg:
	c6 = bJ
	goto z
bd:
	bM = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if bJ != bM {
		bK = bM
		goto bb
	}
	goto bg
be:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 22
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e8
	goto bf
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = am
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dB != 0 {
		goto bh
	}
	be = am
	au = 22
	bf = aZ
	bn = d9
p:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fR == 0 {
		goto F
	}
	if 9 < uint32(au) {
		goto F
	}
	if int32(1)<<(uint(au)%32)&888 != 0 {
		goto bi
	}
F:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fS
	gy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gz
	Fn284(m, b+24)
	a = m.M
	goto a
G:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gE
	Fn2937(m, b+64, b+128)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fT == 0 {
		goto bj
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gI
	bg = b + 108
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dZ = 0
	fV = m.G0
	o = fV - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fW + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	fX = Fn438(m, b+128, o+12)
	a = m.M
	if fX == dZ {
		goto bk
	}
	b9 = m.G1
	Fn223(m, b9+461977, 55, o+31, b9+524500, b9+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dC = -1
	fy = dB + dC
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fy)
	Fn2910(m, b+128, l1, br)
	a = m.M
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fA = fz + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fA)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dD != dC {
		fB = *(*int32)(unsafe.Add(a, uint32(b)+144))
		gw = *(*int64)(unsafe.Add(a, uint32(b)+136))
		be = fB
		au = dD
		bf = b0
		bn = gw
		goto p
	}
	z = b + 24
	bb = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if uint32(bb) < 9 {
		goto bl
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dE != bb {
		b1 = dE
		goto bm
	}
	Fn2935(m, z)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b1 = fC
bm:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b1 + 1
	fD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(fD+b1<<2))) = b0
bn:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b3) < uint32(dI) {
		goto bo
	}
	ai = b3
	aj = 3
	ak = al
d:
	be = ai
	au = aj
	bf = ak&255<<8 | 1
	bn = d9
	goto p
bl:
	dF = b + 28
	if bb == 8 {
		goto bp
	}
	b2 = b + 60
	dG = bb
	dH = dF
bq:
	*(*int32)(unsafe.Add(a, uint32(dH+dG<<2))) = b0
	fG = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fG + 1
	goto bn
bp:
	Fn2935(m, z)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b2 = dF
	dG = fE
	dH = fF
	goto bq
bo:
	dJ = b + 28
	dK = b3
	ar = dI
	as = al
br:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = dK
bs:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+at))))
	switch dM + -9 {
	case 0, 1, 4, 23:
		goto bt
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bu
	case 35:
		goto bv
	default:
	}
	if dM == 93 {
		goto bw
	}
bu:
	ai = at
	aj = 8
	ak = as
	goto d
bx:
	ai = b8
	aj = 3
	ak = aK
	goto d
H:
	if aK != 93 {
		goto by
	}
	ai = aJ
	aj = 19
	ak = as
	goto d
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at + 1
	goto G
bv:
	bc = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bc
	dN = 6
	if uint32(ar) <= uint32(bc) {
		ai = bc
		aj = dN
		ak = as
		goto d
	}
	aJ = bc
bz:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dL+aJ))))
	dO = aK + -9
	if 23 < uint32(dO) {
		goto H
	}
	if int32(1)<<(uint(dO)%32)&8388627 == 0 {
		goto H
	}
	b5 = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if ar != b5 {
		aJ = b5
		goto bz
	}
	ai = ar
	aj = dN
	ak = as
	goto d
bA:
	ai = ar
	aj = 3
	ak = as
	goto d
bt:
	b4 = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b4
	if ar != b4 {
		at = b4
		goto bs
	}
	goto bA
by:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dP != 0 {
		goto bB
	}
	dS = aJ
	dT = 22
bC:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	be = dS
	au = dT
	bf = fL
	bn = gx
	goto p
bD:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bd) < 9 {
		goto bE
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dV != bd {
		b6 = dV
		goto bF
	}
	Fn2935(m, b+24)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = fM
bF:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(fN+b6<<2))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6 + 1
bG:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b8) < uint32(dY) {
		dK = b8
		ar = dY
		as = aK
		goto br
	}
	goto bx
bB:
	dQ = -1
	fH = dP + dQ
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fH)
	Fn2910(m, b+128, l1, aK)
	a = m.M
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fJ = fI + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fJ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dR == dQ {
		goto bD
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dS = fK
	dT = dR
	goto bC
bE:
	if bd != 8 {
		dW = bd
		b7 = b + 60
		dX = dJ
		goto bH
	}
	Fn2935(m, b+24)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dW = fO
	b7 = dJ
	dX = fP
bH:
	*(*int32)(unsafe.Add(a, uint32(dX+dW<<2))) = dU
	fQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fQ + 1
	goto bG
bi:
	Fn2936(m, b+128)
	a = m.M
	goto G
bj:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
bI:
	Fn659(m, b+128)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	fZ = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fZ
	goto a
bk:
	fY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = fY
	gJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bg)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = fU
	*(*int32)(unsafe.Add(a, uint32(bg))) = 2
	m.G0 = o + 32
	goto bI
ab:
	ca = L
	goto ac
l:
	av = 6
	aw = ca
	goto e
ad:
	d1 = 6
	goto ae
af:
	d2 = aY
	goto ag
V:
	cf = ae
	goto W
r:
	aL = 6
	aM = cf
	goto g
X:
	d4 = 6
	goto Y
Z:
	d5 = aW
	goto aa
P:
	ci = ac
	goto Q
q:
	aN = 6
	aO = ci
	goto f
R:
	d7 = 6
	goto S
T:
	d8 = aT
	goto U
}
func Fn2911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, eo, b, co, ep, aS, aT, ab, aU, ax, ac, eq, aV, aW, ad, aX int32
	var ay, ae, er, az, aY, af, aA, aB, L, es, et, eu, ev, ew, bo, cp int32
	var bp, ex, ey, bq, aZ, cq, ez, am, br, cr, cs, bs, eA, ag, eB, ct int32
	var eC, bt, eD, eE, eF, cu, eG, ah, cv, eH, eI, cw, eJ, bu, bv, j int32
	var eK, an, cx, bw, q, eL, k, cy, a0, eM, a1, eN, ao, eO, cz, bx int32
	var cA, cB, aC, cC, eP, cD, eQ, eR, cE, aD, a2, cF, by, bz, eS, bA int32
	var cG, cH, bB, cI, eT, eU, eV, eW, cJ, cK, eX, bC, l, eY, y, bD int32
	var ap, cL, aq, cM, bE, N, cN, bF, eZ, e0, cO, bG, bH, cP, cQ, a3 int32
	var cR, e1, cS, e2, e3, a4, bI, bJ, e4, bK, cT, cU, bL, cV, e5, e6 int32
	var e7, e8, cW, cX, e9, bM, cY, fa, fb, fc, cZ, fd, fe, c0, ff, fg int32
	var fh, c1, fi, fj, fk, fl, c2, fm, fn, c3, c4, c5, fo, fp, c6, a5 int32
	var a6, a7, a8, a9, c7, c8, aE, aF, aG, aH, aI, c9, da, bN, db, bO int32
	var dc, bP, bQ, dd, bR, de, df, bS, dg, dh, di, fq, fr, dj, dk, fs int32
	var ba, bT, dl, dm, dn, r, n, s, t, u, bU, do, bV, bW, bX, dp int32
	var dq, bY, dr, ds, bZ, dt, du, dv, ft, fu, dw, dx, fv, fw, dy, dz int32
	var fx, dA, dB, dC, fy, fz, fA, b0, dD, fB, z, bb, dE, fC, b1, fD int32
	var dF, fE, fF, b2, dG, dH, fG, b3, dI, dJ, dK, ar, as, dL, at, dM int32
	var b4, bc, dN, aJ, aK, dO, b5, dP, dQ, fH, fI, fJ, dR, fK, dS, dT int32
	var fL, dU, bd, dV, fM, b6, fN, fO, fP, dW, b7, dX, fQ, b8, dY, ai int32
	var aj, ak, be, au, bf, fR, fS, fT, bg, fU, dZ, fV, o, fW, fX, b9 int32
	var fY, fZ, f0, d0, f1, f2, ca, cb, f3, cc, f4, cd, f5, ce, f6, d1 int32
	var d2, av, aw, cf, d3, f7, cg, f8, ch, f9, d4, d5, aL, aM, ci, d6 int32
	var ga, cj, gb, ck, gc, d7, d8, aN, aO int32
	var d9, ea, gd, ge, aP, aQ, c, d, e, f, g, h, i, A, O, B int64
	var bh, eb, C, P, ec, D, Q, v, E, bi, R, bj, ed, F, S, ee int64
	var G, T, w, U, H, V, I, W, x, X, J, Y, K, Z, p, aa int64
	var gf, gg, gh, gi, gj, gk, gl, gm, bk, ef, eg, gn, gp, gq, gr, aR int64
	var eh, ei, ej, gs, cl, gt, ek, el, bl, cm, gu, cn, gv, em, en, bm int64
	var gw, gx, bn, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM int64
	_, _, _, _, _, _ = eq, er, es, f6, f9, gc
	al = 0
	d9 = 0
	eo = m.G0
	b = eo - 192
	m.G0 = b
	co = l2 & 255
	switch co + -91 {
	case 0:
		goto I
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto J
	case 11:
		goto K
	case 19:
		goto L
	case 25:
		goto M
	case 32:
		goto N
	default:
	}
	if co == 34 {
		goto O
	}
J:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2939(m, l0, l1+12, l2, ep)
	a = m.M
a:
	m.G0 = b + 192
	return
i:
	if uint32(ab) < uint32(ac) {
		goto P
	}
	ci = ab
Q:
	if uint32(ac) <= uint32(ab) {
		goto q
	}
	d6 = 10
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ab))))
	if ga != 117 {
		aN = d6
		aO = ab
		goto f
	}
	cj = aS + 2
	if uint32(ac) <= uint32(cj) {
		goto q
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aU+cj))))
	if gb != 108 {
		aN = d6
		aO = cj
		goto f
	}
	if uint32(ac) <= uint32(ax) {
		aN = 6
		aO = ci
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ax))))
	gc = base.B2i32(ck == 108)
	if ck == 108 {
		goto R
	}
	d7 = 10
S:
	if ck == 108 {
		goto T
	}
	d8 = ax
U:
	aN = d7
	aO = d8
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
j:
	if uint32(ad) < uint32(ae) {
		goto V
	}
	cf = ad
W:
	if uint32(ae) <= uint32(ad) {
		goto r
	}
	d3 = 10
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ad))))
	if f7 != 114 {
		aL = d3
		aM = ad
		goto g
	}
	cg = aV + 2
	if uint32(ae) <= uint32(cg) {
		goto r
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cg))))
	if f8 != 117 {
		aL = d3
		aM = cg
		goto g
	}
	if uint32(ae) <= uint32(ay) {
		aL = 6
		aM = cf
		goto g
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ay))))
	f9 = base.B2i32(ch == 101)
	if ch == 101 {
		goto X
	}
	d4 = 10
Y:
	if ch == 101 {
		goto Z
	}
	d5 = ay
aa:
	aL = d4
	aM = d5
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	goto a
k:
	if uint32(af) < uint32(L) {
		goto ab
	}
	ca = af
ac:
	if uint32(L) <= uint32(af) {
		goto l
	}
	cb = 10
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+af))))
	if f3 != 97 {
		av = cb
		aw = af
		goto e
	}
	cc = az + 2
	if uint32(L) <= uint32(cc) {
		goto l
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cc))))
	if f4 != 108 {
		av = cb
		aw = cc
		goto e
	}
	cd = az + 3
	if uint32(L) <= uint32(cd) {
		goto l
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cd))))
	if f5 != 115 {
		av = cb
		aw = cd
		goto e
	}
	if uint32(L) <= uint32(aB) {
		av = 6
		aw = ca
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aB))))
	f6 = base.B2i32(ce == 101)
	if ce == 101 {
		goto ad
	}
	d1 = 10
ae:
	if ce == 101 {
		goto af
	}
	d2 = aB
ag:
	av = d1
	aw = d2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	goto a
s:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gM
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d0
	f2 = Fn2929(m, l1+24, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f2
	goto a
t:
	if br != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = am + 1
	fx = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fx
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	goto a
b:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bU == 0 {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if do == 0 {
		goto ai
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gu = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = bV
	bX = bV + 8
	dp = do
	cn = (gu ^ -1) & -9187201950435737472
aj:
	if cn != 0 {
		bZ = bW
		dt = bX
		bm = cn
		goto ak
	}
	dq = bW
	bY = bX
al:
	dr = bY + 8
	ds = dq + -96
	gv = *(*int64)(unsafe.Add(a, uint32(bY)))
	em = -9187201950435737472
	en = gv & em
	if en == em {
		dq = ds
		bY = dr
		goto al
	}
	bZ = ds
	dt = dr
	bm = en ^ -9187201950435737472
ak:
	du = 0
	dv = bZ + (du-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bm)))>>3))*12
	ft = *(*int32)(unsafe.Add(a, uint32(dv+-12)))
	if ft == du {
		goto am
	}
	fu = *(*int32)(unsafe.Add(a, uint32(dv+-8)))
	m.Env.Free(m, fu)
	a = m.M
am:
	dw = dp + -1
	if dw != 0 {
		bW = bZ
		bX = dt
		dp = dw
		cn = (bm + -1) & bm
		goto aj
	}
ai:
	dx = bU * 12 & -8
	if dx+bU == -25 {
		goto u
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.Env.Free(m, fv-dx+-16)
	a = m.M
u:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fw == 0 {
		goto v
	}
	if 9 < uint32(n) {
		goto v
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto a
w:
	r = dl
	n = dm
	s = dn
	t = base.I32_wrap_i64(int64(uint64(cm) >> 32))
	u = base.I32_wrap_i64(cm)
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ba
	dl = ba
	cm = p
	dm = bT
	dn = al
	goto w
an:
	ba = an
	bT = 17
	goto m
n:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bN == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if db == 0 {
		goto ao
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gs = *(*int64)(unsafe.Add(a, uint32(bO)))
	dc = db
	bP = bO
	bQ = bO + 8
	cl = (gs ^ -1) & -9187201950435737472
ap:
	if cl != 0 {
		bS = bP
		dg = bQ
		bl = cl
		goto aq
	}
	dd = bP
	bR = bQ
ar:
	de = bR + 8
	df = dd + -96
	gt = *(*int64)(unsafe.Add(a, uint32(bR)))
	ek = -9187201950435737472
	el = gt & ek
	if el == ek {
		dd = df
		bR = de
		goto ar
	}
	bS = df
	dg = de
	bl = el ^ -9187201950435737472
aq:
	dh = 0
	di = bS + (dh-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bl)))>>3))*12
	fq = *(*int32)(unsafe.Add(a, uint32(di+-12)))
	if fq == dh {
		goto as
	}
	fr = *(*int32)(unsafe.Add(a, uint32(di+-8)))
	m.Env.Free(m, fr)
	a = m.M
as:
	dj = dc + -1
	if dj != 0 {
		dc = dj
		bP = bS
		bQ = dg
		cl = (bl + -1) & bl
		goto ap
	}
ao:
	dk = bN * 12 & -8
	if dk+bN == -25 {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.Env.Free(m, fs-dk+-16)
	a = m.M
	goto h
x:
	if cx != 125 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	goto n
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c9 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = da
	if da != 0 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	r = aE
	n = aF
	s = aG
	t = aH
	u = aI
	goto b
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c7 {
		r = a5
		n = a6
		s = a7
		t = a8
		u = a9
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = c8
	if c8 != 0 {
		r = a5
		n = a6
		s = a7
		t = a8
		u = a9
		goto b
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	r = a5
	n = a6
	s = a7
	t = a8
	u = a9
	goto b
z:
	a5 = c6
	a6 = 6
	a7 = a3
	a8 = aD
	a9 = al
	goto y
at:
	fp = m.G1
	Fn167(m, fp+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	fo = m.G1
	Fn167(m, fo+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	c4 = 0
	c5 = m.Env.PyList_New(m, c4)
	a = m.M
	if c5 == c4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	goto a
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = bp
	goto a
ax:
	fk = *(*int32)(unsafe.Add(a, uint32(aA+af)))
	if fk != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aY
	fl = m.G31
	c2 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < c2 {
		goto ay
	}
	fm = m.G31
	*(*int32)(unsafe.Add(a, uint32(fm))) = c2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fn = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fn
	goto a
az:
	c0 = aX + ad
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c0+2))))
	if ff|fg<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aW
	fh = m.G19
	c1 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < c1 {
		goto aA
	}
	fi = m.G19
	*(*int32)(unsafe.Add(a, uint32(fi))) = c1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fj = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fj
	goto a
aB:
	cY = aU + ab
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cY+2))))
	if fa|fb<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT
	fc = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < cZ {
		goto aC
	}
	fd = m.G15
	*(*int32)(unsafe.Add(a, uint32(fd))) = cZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fe = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fe
	goto a
N:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto au
	}
	eB = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[0])))
	if ct != 0 {
		bt = ct
		goto aD
	}
	eC = Fn267(m)
	a = m.M
	bt = eC
aD:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(bt)))
	cu = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	if cu != 0 {
		ah = cu
		goto aE
	}
	eG = Fn268(m)
	a = m.M
	ah = eG
aE:
	cv = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	eI = m.T0[eH].(func(*base.Module, int32) int32)(m, eF)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ge
	aP = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	aQ = aP ^ base.I64_extend_i32_u(eI)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	O = (aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	bh = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64)))) ^ aQ*B
	eb = *(*int64)(unsafe.Add(a, uint32(ah)+56))
	C = bh ^ eb
	P = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	ec = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	D = C*B ^ (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) ^ ec
	Q = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	v = Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64)))) ^ D*B
	E = *(*int64)(unsafe.Add(a, uint32(ah)))
	bi = E ^ -1
	R = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bi
	bj = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(R<<(uint(c)%64)|R&d<<(uint(e)%64)|(R&f<<(uint(g)%64)|R&h<<(uint(i)%64))|(int64(uint64(R)>>(uint(i)%64))&h|int64(uint64(R)>>(uint(g)%64))&f|(int64(uint64(R)>>(uint(e)%64))&d|int64(uint64(R)>>(uint(c)%64))))^v*bj, v)
	ed = *(*int64)(unsafe.Add(a, uint32(ah)+48))
	F = bh ^ ed
	S = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	ee = *(*int64)(unsafe.Add(a, uint32(ah)+40))
	G = F*B ^ (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))) ^ ee
	T = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	w = T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64)))) ^ G*B
	U = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(U<<(uint(c)%64)|U&d<<(uint(e)%64)|(U&f<<(uint(g)%64)|U&h<<(uint(i)%64))|(int64(uint64(U)>>(uint(i)%64))&h|int64(uint64(U)>>(uint(g)%64))&f|(int64(uint64(U)>>(uint(e)%64))&d|int64(uint64(U)>>(uint(c)%64))))^w*bj, w)
	H = bh ^ ee
	V = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	I = eb ^ (H*B ^ (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))))
	W = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	x = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ I*B
	X = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(X<<(uint(c)%64)|X&d<<(uint(e)%64)|(X&f<<(uint(g)%64)|X&h<<(uint(i)%64))|(int64(uint64(X)>>(uint(i)%64))&h|int64(uint64(X)>>(uint(g)%64))&f|(int64(uint64(X)>>(uint(e)%64))&d|int64(uint64(X)>>(uint(c)%64))))^x*bj, x)
	J = bh ^ ec
	Y = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	K = ed ^ (J*B ^ (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))))
	Z = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * A
	p = Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64)))) ^ K*B
	aa = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(aa<<(uint(c)%64)|aa&d<<(uint(e)%64)|(aa&f<<(uint(g)%64)|aa&h<<(uint(i)%64))|(int64(uint64(aa)>>(uint(i)%64))&h|int64(uint64(aa)>>(uint(g)%64))&f|(int64(uint64(aa)>>(uint(e)%64))&d|int64(uint64(aa)>>(uint(c)%64))))^p*bj, p)
	cw = 4
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bu = eJ + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) <= uint32(bu) {
		ba = bu
		bT = cw
		goto m
	}
	j = l1 + 12
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	an = bu
aF:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(eK+an))))
	bw = cx + -9
	if 25 < uint32(bw) {
		goto x
	}
	if int32(1)<<(uint(bw)%32)&8388627 != 0 {
		goto aG
	}
	if bw != 25 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	q = b + 64
	eL = m.G0
	k = eL - 48
	m.G0 = k
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cy, a0, eM, l1, 0)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gg
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if eN != 1 {
		goto aH
	}
	gh = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gi
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a1
A:
	m.G0 = k + 48
	cB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cC != -1 {
		dl = cB
		cm = bk
		dm = cC
		dn = aC
		goto w
	}
	if aC == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bk
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+64, b+128, base.I32_wrap_i64(bk), base.I32_wrap_i64(int64(uint64(bk)>>32)), eP)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cD == -1 {
		goto aI
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+72))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = eQ
	n = cD
	s = eR
	t = base.I32_wrap_i64(int64(uint64(ef) >> 32))
	u = base.I32_wrap_i64(ef)
	goto b
I:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = ey + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aZ) <= uint32(bq) {
		bs = bq
		goto aJ
	}
	cq = b + 116
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = bq
aK:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ez+am))))
	cr = br + -9
	if 23 < uint32(cr) {
		goto t
	}
	if int32(1)<<(uint(cr)%32)&8388627 == 0 {
		goto t
	}
	cs = am + 1
	if aZ != cs {
		am = cs
		goto aK
	}
	bs = aZ
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eA != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
O:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+128, et, eu, ev, l1, base.B2i32(ew == 2))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ex != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	d0 = cp
	goto s
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = az + 5
	af = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = az + 4
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = base.B2i32(uint32(L) <= uint32(aB))
	if uint32(L) <= uint32(aB) {
		goto k
	}
	if uint32(af) <= uint32(aY) {
		goto ax
	}
	goto k
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = aV + 4
	ad = aV + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aV + 3
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	er = base.B2i32(uint32(ae) <= uint32(ay))
	if uint32(ae) <= uint32(ay) {
		goto j
	}
	if uint32(ad) <= uint32(aW) {
		goto az
	}
	goto j
L:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = aS + 4
	ab = aS + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = aS + 3
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eq = base.B2i32(uint32(ac) <= uint32(ax))
	if uint32(ac) <= uint32(ax) {
		goto i
	}
	if uint32(ab) <= uint32(aT) {
		goto aB
	}
	goto i
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if bp != -1 {
		goto aw
	}
	d0 = bo
	goto s
aI:
	aD = l1 + 24
	a2 = Fn2929(m, aD, b+176)
	a = m.M
	cF = 6
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(by) < uint32(bz) {
		goto aM
	}
	aE = by
	aF = cF
	aG = aC
	aH = aD
	aI = al
	goto o
aN:
	ba = bv
	bT = cw
	goto m
aG:
	cE = an + 1
	if bv != cE {
		an = cE
		goto aF
	}
	goto aN
aH:
	gj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gk
	if uint32(a0) <= uint32(a1) {
		bx = a1
		goto B
	}
	ao = a1
aO:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cy+ao))))
	switch eO + -9 {
	case 0, 1, 4, 23:
		goto aP
	default:
	case 49:
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cA = ao
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cA
	goto A
aQ:
	gl = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gm
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao + 1
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cA = bx
	goto aR
aS:
	bx = a0
	goto B
aP:
	cz = ao + 1
	if a0 != cz {
		ao = cz
		goto aO
	}
	goto aS
aM:
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = by
aT:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(eS+bA))))
	cH = cG + -9
	if 23 < uint32(cH) {
		goto aU
	}
	if int32(1)<<(uint(cH)%32)&8388627 != 0 {
		goto aV
	}
aU:
	bB = b + 64
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cI == 0 {
		goto aW
	}
	eT = cI + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eT)
	Fn2911(m, bB, l1, cG)
	a = m.M
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eV = eU + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eV)
aX:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cK != -1 {
		eg = *(*int64)(unsafe.Add(a, uint32(b)+72))
		eX = *(*int32)(unsafe.Add(a, uint32(b)+80))
		aE = eX
		aF = cK
		aG = cJ
		aH = base.I32_wrap_i64(int64(uint64(eg) >> 32))
		aI = base.I32_wrap_i64(eg)
		goto o
	}
	Fn2931(m, ag, a2, cJ)
	a = m.M
aY:
	l = b + 64
	eY = m.G0
	y = eY - 32
	m.G0 = y
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ap) <= uint32(bD) {
		cP = bD
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = bD
aZ:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL+aq))))
	switch cM + -9 {
	case 0, 1, 4, 23:
		goto a0
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a1
	case 35:
		goto a2
	default:
	}
	if cM == 125 {
		goto a3
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = y + 32
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cR == -1 {
		goto a4
	}
	r = cQ
	n = cR
	s = a3
	t = base.I32_wrap_i64(int64(uint64(aR) >> 32))
	u = base.I32_wrap_i64(aR)
	goto b
a5:
	aE = bz
	aF = cF
	aG = aC
	aH = aD
	aI = al
	goto o
aV:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aT
	}
	goto a5
aW:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = eW
	goto aX
D:
	if cN == 125 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a7:
	cP = ap
	goto C
a0:
	bH = aq + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if ap != bH {
		aq = bH
		goto aZ
	}
	goto a7
a3:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq + 1
	goto c
a2:
	bE = aq + 1
	if uint32(ap) <= uint32(bE) {
		bG = bE
		goto E
	}
	N = bE
a8:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cL+N))))
	bF = cN + -9
	if 25 < uint32(bF) {
		goto D
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto a9
	}
	if bF != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	Fn2928(m, y+12, j, l1)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if eZ != -1 {
		e0 = *(*int32)(unsafe.Add(a, uint32(y)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = e0
		gn = *(*int64)(unsafe.Add(a, uint32(y)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(y)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gp
		goto c
	}
	gq = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
ba:
	bG = ap
	goto E
a9:
	cO = N + 1
	if uint32(cO) < uint32(ap) {
		N = cO
		goto a8
	}
	goto ba
a6:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
a4:
	if a3 == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aR
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+64, b+128, base.I32_wrap_i64(aR), base.I32_wrap_i64(int64(uint64(aR)>>32)), e1)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cS != -1 {
		eh = *(*int64)(unsafe.Add(a, uint32(b)+72))
		e2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		e3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
		r = e2
		n = cS
		s = e3
		t = base.I32_wrap_i64(int64(uint64(eh) >> 32))
		u = base.I32_wrap_i64(eh)
		goto b
	}
	a4 = Fn2929(m, aD, b+24)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(bI) < uint32(bJ)) {
		c6 = bI
		goto z
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = bI
bb:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e4+bK))))
	cU = cT + -9
	if 23 < uint32(cU) {
		goto bc
	}
	if int32(1)<<(uint(cU)%32)&8388627 != 0 {
		goto bd
	}
bc:
	bL = b + 64
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cV == 0 {
		goto be
	}
	e5 = cV + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e5)
	Fn2911(m, bL, l1, cT)
	a = m.M
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e7 = e6 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e7)
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cX != -1 {
		ei = *(*int64)(unsafe.Add(a, uint32(b)+72))
		e9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		a5 = e9
		a6 = cX
		a7 = cW
		a8 = base.I32_wrap_i64(int64(uint64(ei) >> 32))
		a9 = base.I32_wrap_i64(ei)
		goto y
	}
	Fn2931(m, ag, a4, cW)
	a = m.M
	goto aY
bg:
	c6 = bJ
	goto z
bd:
	bM = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if bJ != bM {
		bK = bM
		goto bb
	}
	goto bg
be:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 22
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e8
	goto bf
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = am
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dB != 0 {
		goto bh
	}
	be = am
	au = 22
	bf = aZ
	bn = d9
p:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fR == 0 {
		goto F
	}
	if 9 < uint32(au) {
		goto F
	}
	if int32(1)<<(uint(au)%32)&888 != 0 {
		goto bi
	}
F:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fS
	gy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gz
	Fn284(m, b+24)
	a = m.M
	goto a
G:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gE
	Fn2937(m, b+64, b+128)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fT == 0 {
		goto bj
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gI
	bg = b + 108
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dZ = 0
	fV = m.G0
	o = fV - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fW + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	fX = Fn438(m, b+128, o+12)
	a = m.M
	if fX == dZ {
		goto bk
	}
	b9 = m.G1
	Fn223(m, b9+461977, 55, o+31, b9+524500, b9+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dC = -1
	fy = dB + dC
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fy)
	Fn2911(m, b+128, l1, br)
	a = m.M
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fA = fz + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fA)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dD != dC {
		fB = *(*int32)(unsafe.Add(a, uint32(b)+144))
		gw = *(*int64)(unsafe.Add(a, uint32(b)+136))
		be = fB
		au = dD
		bf = b0
		bn = gw
		goto p
	}
	z = b + 24
	bb = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if uint32(bb) < 9 {
		goto bl
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dE != bb {
		b1 = dE
		goto bm
	}
	Fn2935(m, z)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b1 = fC
bm:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b1 + 1
	fD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(fD+b1<<2))) = b0
bn:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b3) < uint32(dI) {
		goto bo
	}
	ai = b3
	aj = 3
	ak = al
d:
	be = ai
	au = aj
	bf = ak&255<<8 | 1
	bn = d9
	goto p
bl:
	dF = b + 28
	if bb == 8 {
		goto bp
	}
	b2 = b + 60
	dG = bb
	dH = dF
bq:
	*(*int32)(unsafe.Add(a, uint32(dH+dG<<2))) = b0
	fG = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fG + 1
	goto bn
bp:
	Fn2935(m, z)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b2 = dF
	dG = fE
	dH = fF
	goto bq
bo:
	dJ = b + 28
	dK = b3
	ar = dI
	as = al
br:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = dK
bs:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+at))))
	switch dM + -9 {
	case 0, 1, 4, 23:
		goto bt
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bu
	case 35:
		goto bv
	default:
	}
	if dM == 93 {
		goto bw
	}
bu:
	ai = at
	aj = 8
	ak = as
	goto d
bx:
	ai = b8
	aj = 3
	ak = aK
	goto d
H:
	if aK != 93 {
		goto by
	}
	ai = aJ
	aj = 19
	ak = as
	goto d
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at + 1
	goto G
bv:
	bc = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bc
	dN = 6
	if uint32(ar) <= uint32(bc) {
		ai = bc
		aj = dN
		ak = as
		goto d
	}
	aJ = bc
bz:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dL+aJ))))
	dO = aK + -9
	if 23 < uint32(dO) {
		goto H
	}
	if int32(1)<<(uint(dO)%32)&8388627 == 0 {
		goto H
	}
	b5 = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if ar != b5 {
		aJ = b5
		goto bz
	}
	ai = ar
	aj = dN
	ak = as
	goto d
bA:
	ai = ar
	aj = 3
	ak = as
	goto d
bt:
	b4 = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b4
	if ar != b4 {
		at = b4
		goto bs
	}
	goto bA
by:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dP != 0 {
		goto bB
	}
	dS = aJ
	dT = 22
bC:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	be = dS
	au = dT
	bf = fL
	bn = gx
	goto p
bD:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bd) < 9 {
		goto bE
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dV != bd {
		b6 = dV
		goto bF
	}
	Fn2935(m, b+24)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = fM
bF:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(fN+b6<<2))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6 + 1
bG:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b8) < uint32(dY) {
		dK = b8
		ar = dY
		as = aK
		goto br
	}
	goto bx
bB:
	dQ = -1
	fH = dP + dQ
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fH)
	Fn2911(m, b+128, l1, aK)
	a = m.M
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fJ = fI + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fJ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dR == dQ {
		goto bD
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dS = fK
	dT = dR
	goto bC
bE:
	if bd != 8 {
		dW = bd
		b7 = b + 60
		dX = dJ
		goto bH
	}
	Fn2935(m, b+24)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dW = fO
	b7 = dJ
	dX = fP
bH:
	*(*int32)(unsafe.Add(a, uint32(dX+dW<<2))) = dU
	fQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fQ + 1
	goto bG
bi:
	Fn2936(m, b+128)
	a = m.M
	goto G
bj:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
bI:
	Fn659(m, b+128)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	fZ = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fZ
	goto a
bk:
	fY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = fY
	gJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bg)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = fU
	*(*int32)(unsafe.Add(a, uint32(bg))) = 2
	m.G0 = o + 32
	goto bI
ab:
	ca = L
	goto ac
l:
	av = 6
	aw = ca
	goto e
ad:
	d1 = 6
	goto ae
af:
	d2 = aY
	goto ag
V:
	cf = ae
	goto W
r:
	aL = 6
	aM = cf
	goto g
X:
	d4 = 6
	goto Y
Z:
	d5 = aW
	goto aa
P:
	ci = ac
	goto Q
q:
	aN = 6
	aO = ci
	goto f
R:
	d7 = 6
	goto S
T:
	d8 = aT
	goto U
}
func Fn2912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, eo, b, co, ep, aS, aT, ab, aU, ax, ac, eq, aV, aW, ad, aX int32
	var ay, ae, er, az, aY, af, aA, aB, L, es, et, eu, ev, ew, bo, cp int32
	var bp, ex, ey, bq, aZ, cq, ez, am, br, cr, cs, bs, eA, ag, eB, ct int32
	var eC, bt, eD, eE, eF, cu, eG, ah, cv, eH, eI, cw, eJ, bu, bv, j int32
	var eK, an, cx, bw, q, eL, k, cy, a0, eM, a1, eN, ao, eO, cz, bx int32
	var cA, cB, aC, cC, eP, cD, eQ, eR, cE, aD, a2, cF, by, bz, eS, bA int32
	var cG, cH, bB, cI, eT, eU, eV, eW, cJ, cK, eX, bC, l, eY, y, bD int32
	var ap, cL, aq, cM, bE, N, cN, bF, eZ, e0, cO, bG, bH, cP, cQ, a3 int32
	var cR, e1, cS, e2, e3, a4, bI, bJ, e4, bK, cT, cU, bL, cV, e5, e6 int32
	var e7, e8, cW, cX, e9, bM, cY, fa, fb, fc, cZ, fd, fe, c0, ff, fg int32
	var fh, c1, fi, fj, fk, fl, c2, fm, fn, c3, c4, c5, fo, fp, c6, a5 int32
	var a6, a7, a8, a9, c7, c8, aE, aF, aG, aH, aI, c9, da, bN, db, bO int32
	var dc, bP, bQ, dd, bR, de, df, bS, dg, dh, di, fq, fr, dj, dk, fs int32
	var ba, bT, dl, dm, dn, r, n, s, t, u, bU, do, bV, bW, bX, dp int32
	var dq, bY, dr, ds, bZ, dt, du, dv, ft, fu, dw, dx, fv, fw, dy, dz int32
	var fx, dA, dB, dC, fy, fz, fA, b0, dD, fB, z, bb, dE, fC, b1, fD int32
	var dF, fE, fF, b2, dG, dH, fG, b3, dI, dJ, dK, ar, as, dL, at, dM int32
	var b4, bc, dN, aJ, aK, dO, b5, dP, dQ, fH, fI, fJ, dR, fK, dS, dT int32
	var fL, dU, bd, dV, fM, b6, fN, fO, fP, dW, b7, dX, fQ, b8, dY, ai int32
	var aj, ak, be, au, bf, fR, fS, fT, bg, fU, dZ, fV, o, fW, fX, b9 int32
	var fY, fZ, f0, d0, f1, f2, ca, cb, f3, cc, f4, cd, f5, ce, f6, d1 int32
	var d2, av, aw, cf, d3, f7, cg, f8, ch, f9, d4, d5, aL, aM, ci, d6 int32
	var ga, cj, gb, ck, gc, d7, d8, aN, aO int32
	var d9, ea, gd, ge, aP, aQ, c, d, e, f, g, h, i, A, O, B int64
	var bh, eb, C, P, ec, D, Q, v, E, bi, R, bj, ed, F, S, ee int64
	var G, T, w, U, H, V, I, W, x, X, J, Y, K, Z, p, aa int64
	var gf, gg, gh, gi, gj, gk, gl, gm, bk, ef, eg, gn, gp, gq, gr, aR int64
	var eh, ei, ej, gs, cl, gt, ek, el, bl, cm, gu, cn, gv, em, en, bm int64
	var gw, gx, bn, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM int64
	_, _, _, _, _, _ = eq, er, es, f6, f9, gc
	al = 0
	d9 = 0
	eo = m.G0
	b = eo - 192
	m.G0 = b
	co = l2 & 255
	switch co + -91 {
	case 0:
		goto I
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto J
	case 11:
		goto K
	case 19:
		goto L
	case 25:
		goto M
	case 32:
		goto N
	default:
	}
	if co == 34 {
		goto O
	}
J:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2941(m, l0, l1+12, l2, ep)
	a = m.M
a:
	m.G0 = b + 192
	return
i:
	if uint32(ab) < uint32(ac) {
		goto P
	}
	ci = ab
Q:
	if uint32(ac) <= uint32(ab) {
		goto q
	}
	d6 = 10
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ab))))
	if ga != 117 {
		aN = d6
		aO = ab
		goto f
	}
	cj = aS + 2
	if uint32(ac) <= uint32(cj) {
		goto q
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aU+cj))))
	if gb != 108 {
		aN = d6
		aO = cj
		goto f
	}
	if uint32(ac) <= uint32(ax) {
		aN = 6
		aO = ci
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ax))))
	gc = base.B2i32(ck == 108)
	if ck == 108 {
		goto R
	}
	d7 = 10
S:
	if ck == 108 {
		goto T
	}
	d8 = ax
U:
	aN = d7
	aO = d8
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
j:
	if uint32(ad) < uint32(ae) {
		goto V
	}
	cf = ad
W:
	if uint32(ae) <= uint32(ad) {
		goto r
	}
	d3 = 10
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ad))))
	if f7 != 114 {
		aL = d3
		aM = ad
		goto g
	}
	cg = aV + 2
	if uint32(ae) <= uint32(cg) {
		goto r
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cg))))
	if f8 != 117 {
		aL = d3
		aM = cg
		goto g
	}
	if uint32(ae) <= uint32(ay) {
		aL = 6
		aM = cf
		goto g
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ay))))
	f9 = base.B2i32(ch == 101)
	if ch == 101 {
		goto X
	}
	d4 = 10
Y:
	if ch == 101 {
		goto Z
	}
	d5 = ay
aa:
	aL = d4
	aM = d5
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	goto a
k:
	if uint32(af) < uint32(L) {
		goto ab
	}
	ca = af
ac:
	if uint32(L) <= uint32(af) {
		goto l
	}
	cb = 10
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+af))))
	if f3 != 97 {
		av = cb
		aw = af
		goto e
	}
	cc = az + 2
	if uint32(L) <= uint32(cc) {
		goto l
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cc))))
	if f4 != 108 {
		av = cb
		aw = cc
		goto e
	}
	cd = az + 3
	if uint32(L) <= uint32(cd) {
		goto l
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cd))))
	if f5 != 115 {
		av = cb
		aw = cd
		goto e
	}
	if uint32(L) <= uint32(aB) {
		av = 6
		aw = ca
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aB))))
	f6 = base.B2i32(ce == 101)
	if ce == 101 {
		goto ad
	}
	d1 = 10
ae:
	if ce == 101 {
		goto af
	}
	d2 = aB
ag:
	av = d1
	aw = d2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	goto a
s:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gM
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d0
	f2 = Fn2929(m, l1+24, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f2
	goto a
t:
	if br != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = am + 1
	fx = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fx
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	goto a
b:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bU == 0 {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if do == 0 {
		goto ai
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gu = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = bV
	bX = bV + 8
	dp = do
	cn = (gu ^ -1) & -9187201950435737472
aj:
	if cn != 0 {
		bZ = bW
		dt = bX
		bm = cn
		goto ak
	}
	dq = bW
	bY = bX
al:
	dr = bY + 8
	ds = dq + -96
	gv = *(*int64)(unsafe.Add(a, uint32(bY)))
	em = -9187201950435737472
	en = gv & em
	if en == em {
		dq = ds
		bY = dr
		goto al
	}
	bZ = ds
	dt = dr
	bm = en ^ -9187201950435737472
ak:
	du = 0
	dv = bZ + (du-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bm)))>>3))*12
	ft = *(*int32)(unsafe.Add(a, uint32(dv+-12)))
	if ft == du {
		goto am
	}
	fu = *(*int32)(unsafe.Add(a, uint32(dv+-8)))
	m.Env.Free(m, fu)
	a = m.M
am:
	dw = dp + -1
	if dw != 0 {
		bW = bZ
		bX = dt
		dp = dw
		cn = (bm + -1) & bm
		goto aj
	}
ai:
	dx = bU * 12 & -8
	if dx+bU == -25 {
		goto u
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.Env.Free(m, fv-dx+-16)
	a = m.M
u:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fw == 0 {
		goto v
	}
	if 9 < uint32(n) {
		goto v
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz
	if dz != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto a
w:
	r = dl
	n = dm
	s = dn
	t = base.I32_wrap_i64(int64(uint64(cm) >> 32))
	u = base.I32_wrap_i64(cm)
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ba
	dl = ba
	cm = p
	dm = bT
	dn = al
	goto w
an:
	ba = an
	bT = 17
	goto m
n:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bN == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if db == 0 {
		goto ao
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gs = *(*int64)(unsafe.Add(a, uint32(bO)))
	dc = db
	bP = bO
	bQ = bO + 8
	cl = (gs ^ -1) & -9187201950435737472
ap:
	if cl != 0 {
		bS = bP
		dg = bQ
		bl = cl
		goto aq
	}
	dd = bP
	bR = bQ
ar:
	de = bR + 8
	df = dd + -96
	gt = *(*int64)(unsafe.Add(a, uint32(bR)))
	ek = -9187201950435737472
	el = gt & ek
	if el == ek {
		dd = df
		bR = de
		goto ar
	}
	bS = df
	dg = de
	bl = el ^ -9187201950435737472
aq:
	dh = 0
	di = bS + (dh-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bl)))>>3))*12
	fq = *(*int32)(unsafe.Add(a, uint32(di+-12)))
	if fq == dh {
		goto as
	}
	fr = *(*int32)(unsafe.Add(a, uint32(di+-8)))
	m.Env.Free(m, fr)
	a = m.M
as:
	dj = dc + -1
	if dj != 0 {
		dc = dj
		bP = bS
		bQ = dg
		cl = (bl + -1) & bl
		goto ap
	}
ao:
	dk = bN * 12 & -8
	if dk+bN == -25 {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.Env.Free(m, fs-dk+-16)
	a = m.M
	goto h
x:
	if cx != 125 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	goto n
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c9 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = da
	if da != 0 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	r = aE
	n = aF
	s = aG
	t = aH
	u = aI
	goto b
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c7 {
		r = a5
		n = a6
		s = a7
		t = a8
		u = a9
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = c8
	if c8 != 0 {
		r = a5
		n = a6
		s = a7
		t = a8
		u = a9
		goto b
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	r = a5
	n = a6
	s = a7
	t = a8
	u = a9
	goto b
z:
	a5 = c6
	a6 = 6
	a7 = a3
	a8 = aD
	a9 = al
	goto y
at:
	fp = m.G1
	Fn167(m, fp+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	fo = m.G1
	Fn167(m, fo+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	c4 = 0
	c5 = m.Env.PyList_New(m, c4)
	a = m.M
	if c5 == c4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	goto a
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	ej = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = bp
	goto a
ax:
	fk = *(*int32)(unsafe.Add(a, uint32(aA+af)))
	if fk != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aY
	fl = m.G31
	c2 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < c2 {
		goto ay
	}
	fm = m.G31
	*(*int32)(unsafe.Add(a, uint32(fm))) = c2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fn = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fn
	goto a
az:
	c0 = aX + ad
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c0+2))))
	if ff|fg<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aW
	fh = m.G19
	c1 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < c1 {
		goto aA
	}
	fi = m.G19
	*(*int32)(unsafe.Add(a, uint32(fi))) = c1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fj = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fj
	goto a
aB:
	cY = aU + ab
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cY+2))))
	if fa|fb<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT
	fc = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < cZ {
		goto aC
	}
	fd = m.G15
	*(*int32)(unsafe.Add(a, uint32(fd))) = cZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fe = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fe
	goto a
N:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto au
	}
	eB = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[0])))
	if ct != 0 {
		bt = ct
		goto aD
	}
	eC = Fn267(m)
	a = m.M
	bt = eC
aD:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(bt)))
	cu = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	if cu != 0 {
		ah = cu
		goto aE
	}
	eG = Fn268(m)
	a = m.M
	ah = eG
aE:
	cv = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	eI = m.T0[eH].(func(*base.Module, int32) int32)(m, eF)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ge
	aP = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	aQ = aP ^ base.I64_extend_i32_u(eI)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	O = (aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	bh = O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64)))) ^ aQ*B
	eb = *(*int64)(unsafe.Add(a, uint32(ah)+56))
	C = bh ^ eb
	P = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	ec = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	D = C*B ^ (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) ^ ec
	Q = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	v = Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64)))) ^ D*B
	E = *(*int64)(unsafe.Add(a, uint32(ah)))
	bi = E ^ -1
	R = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bi
	bj = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(R<<(uint(c)%64)|R&d<<(uint(e)%64)|(R&f<<(uint(g)%64)|R&h<<(uint(i)%64))|(int64(uint64(R)>>(uint(i)%64))&h|int64(uint64(R)>>(uint(g)%64))&f|(int64(uint64(R)>>(uint(e)%64))&d|int64(uint64(R)>>(uint(c)%64))))^v*bj, v)
	ed = *(*int64)(unsafe.Add(a, uint32(ah)+48))
	F = bh ^ ed
	S = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	ee = *(*int64)(unsafe.Add(a, uint32(ah)+40))
	G = F*B ^ (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))) ^ ee
	T = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	w = T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64)))) ^ G*B
	U = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(U<<(uint(c)%64)|U&d<<(uint(e)%64)|(U&f<<(uint(g)%64)|U&h<<(uint(i)%64))|(int64(uint64(U)>>(uint(i)%64))&h|int64(uint64(U)>>(uint(g)%64))&f|(int64(uint64(U)>>(uint(e)%64))&d|int64(uint64(U)>>(uint(c)%64))))^w*bj, w)
	H = bh ^ ee
	V = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	I = eb ^ (H*B ^ (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))))
	W = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	x = W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64)))) ^ I*B
	X = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(X<<(uint(c)%64)|X&d<<(uint(e)%64)|(X&f<<(uint(g)%64)|X&h<<(uint(i)%64))|(int64(uint64(X)>>(uint(i)%64))&h|int64(uint64(X)>>(uint(g)%64))&f|(int64(uint64(X)>>(uint(e)%64))&d|int64(uint64(X)>>(uint(c)%64))))^x*bj, x)
	J = bh ^ ec
	Y = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	K = ed ^ (J*B ^ (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))))
	Z = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * A
	p = Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64)))) ^ K*B
	aa = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bi
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(aa<<(uint(c)%64)|aa&d<<(uint(e)%64)|(aa&f<<(uint(g)%64)|aa&h<<(uint(i)%64))|(int64(uint64(aa)>>(uint(i)%64))&h|int64(uint64(aa)>>(uint(g)%64))&f|(int64(uint64(aa)>>(uint(e)%64))&d|int64(uint64(aa)>>(uint(c)%64))))^p*bj, p)
	cw = 4
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bu = eJ + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) <= uint32(bu) {
		ba = bu
		bT = cw
		goto m
	}
	j = l1 + 12
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	an = bu
aF:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(eK+an))))
	bw = cx + -9
	if 25 < uint32(bw) {
		goto x
	}
	if int32(1)<<(uint(bw)%32)&8388627 != 0 {
		goto aG
	}
	if bw != 25 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	q = b + 64
	eL = m.G0
	k = eL - 48
	m.G0 = k
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cy, a0, eM, l1, 0)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gg
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if eN != 1 {
		goto aH
	}
	gh = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gi
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a1
A:
	m.G0 = k + 48
	cB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cC != -1 {
		dl = cB
		cm = bk
		dm = cC
		dn = aC
		goto w
	}
	if aC == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bk
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+64, b+128, base.I32_wrap_i64(bk), base.I32_wrap_i64(int64(uint64(bk)>>32)), eP)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cD == -1 {
		goto aI
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+72))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = eQ
	n = cD
	s = eR
	t = base.I32_wrap_i64(int64(uint64(ef) >> 32))
	u = base.I32_wrap_i64(ef)
	goto b
I:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = ey + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aZ) <= uint32(bq) {
		bs = bq
		goto aJ
	}
	cq = b + 116
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = bq
aK:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ez+am))))
	cr = br + -9
	if 23 < uint32(cr) {
		goto t
	}
	if int32(1)<<(uint(cr)%32)&8388627 == 0 {
		goto t
	}
	cs = am + 1
	if aZ != cs {
		am = cs
		goto aK
	}
	bs = aZ
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eA != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
O:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+128, et, eu, ev, l1, base.B2i32(ew == 2))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ex != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	d0 = cp
	goto s
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = az + 5
	af = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = az + 4
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = base.B2i32(uint32(L) <= uint32(aB))
	if uint32(L) <= uint32(aB) {
		goto k
	}
	if uint32(af) <= uint32(aY) {
		goto ax
	}
	goto k
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = aV + 4
	ad = aV + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aV + 3
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	er = base.B2i32(uint32(ae) <= uint32(ay))
	if uint32(ae) <= uint32(ay) {
		goto j
	}
	if uint32(ad) <= uint32(aW) {
		goto az
	}
	goto j
L:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = aS + 4
	ab = aS + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = aS + 3
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eq = base.B2i32(uint32(ac) <= uint32(ax))
	if uint32(ac) <= uint32(ax) {
		goto i
	}
	if uint32(ab) <= uint32(aT) {
		goto aB
	}
	goto i
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	if bp != -1 {
		goto aw
	}
	d0 = bo
	goto s
aI:
	aD = l1 + 24
	a2 = Fn2929(m, aD, b+176)
	a = m.M
	cF = 6
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(by) < uint32(bz) {
		goto aM
	}
	aE = by
	aF = cF
	aG = aC
	aH = aD
	aI = al
	goto o
aN:
	ba = bv
	bT = cw
	goto m
aG:
	cE = an + 1
	if bv != cE {
		an = cE
		goto aF
	}
	goto aN
aH:
	gj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gk
	if uint32(a0) <= uint32(a1) {
		bx = a1
		goto B
	}
	ao = a1
aO:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cy+ao))))
	switch eO + -9 {
	case 0, 1, 4, 23:
		goto aP
	default:
	case 49:
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cA = ao
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cA
	goto A
aQ:
	gl = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gm
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao + 1
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cA = bx
	goto aR
aS:
	bx = a0
	goto B
aP:
	cz = ao + 1
	if a0 != cz {
		ao = cz
		goto aO
	}
	goto aS
aM:
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = by
aT:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(eS+bA))))
	cH = cG + -9
	if 23 < uint32(cH) {
		goto aU
	}
	if int32(1)<<(uint(cH)%32)&8388627 != 0 {
		goto aV
	}
aU:
	bB = b + 64
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cI == 0 {
		goto aW
	}
	eT = cI + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eT)
	Fn2912(m, bB, l1, cG)
	a = m.M
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eV = eU + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(eV)
aX:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cK != -1 {
		eg = *(*int64)(unsafe.Add(a, uint32(b)+72))
		eX = *(*int32)(unsafe.Add(a, uint32(b)+80))
		aE = eX
		aF = cK
		aG = cJ
		aH = base.I32_wrap_i64(int64(uint64(eg) >> 32))
		aI = base.I32_wrap_i64(eg)
		goto o
	}
	Fn2931(m, ag, a2, cJ)
	a = m.M
aY:
	l = b + 64
	eY = m.G0
	y = eY - 32
	m.G0 = y
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ap) <= uint32(bD) {
		cP = bD
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = bD
aZ:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL+aq))))
	switch cM + -9 {
	case 0, 1, 4, 23:
		goto a0
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a1
	case 35:
		goto a2
	default:
	}
	if cM == 125 {
		goto a3
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = y + 32
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cR == -1 {
		goto a4
	}
	r = cQ
	n = cR
	s = a3
	t = base.I32_wrap_i64(int64(uint64(aR) >> 32))
	u = base.I32_wrap_i64(aR)
	goto b
a5:
	aE = bz
	aF = cF
	aG = aC
	aH = aD
	aI = al
	goto o
aV:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aT
	}
	goto a5
aW:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = eW
	goto aX
D:
	if cN == 125 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a7:
	cP = ap
	goto C
a0:
	bH = aq + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if ap != bH {
		aq = bH
		goto aZ
	}
	goto a7
a3:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq + 1
	goto c
a2:
	bE = aq + 1
	if uint32(ap) <= uint32(bE) {
		bG = bE
		goto E
	}
	N = bE
a8:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cL+N))))
	bF = cN + -9
	if 25 < uint32(bF) {
		goto D
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto a9
	}
	if bF != 25 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	Fn2928(m, y+12, j, l1)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if eZ != -1 {
		e0 = *(*int32)(unsafe.Add(a, uint32(y)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = e0
		gn = *(*int64)(unsafe.Add(a, uint32(y)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(y)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gp
		goto c
	}
	gq = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
ba:
	bG = ap
	goto E
a9:
	cO = N + 1
	if uint32(cO) < uint32(ap) {
		N = cO
		goto a8
	}
	goto ba
a6:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
a4:
	if a3 == 2 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aR
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+64, b+128, base.I32_wrap_i64(aR), base.I32_wrap_i64(int64(uint64(aR)>>32)), e1)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cS != -1 {
		eh = *(*int64)(unsafe.Add(a, uint32(b)+72))
		e2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		e3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
		r = e2
		n = cS
		s = e3
		t = base.I32_wrap_i64(int64(uint64(eh) >> 32))
		u = base.I32_wrap_i64(eh)
		goto b
	}
	a4 = Fn2929(m, aD, b+24)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(bI) < uint32(bJ)) {
		c6 = bI
		goto z
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = bI
bb:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e4+bK))))
	cU = cT + -9
	if 23 < uint32(cU) {
		goto bc
	}
	if int32(1)<<(uint(cU)%32)&8388627 != 0 {
		goto bd
	}
bc:
	bL = b + 64
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cV == 0 {
		goto be
	}
	e5 = cV + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e5)
	Fn2912(m, bL, l1, cT)
	a = m.M
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e7 = e6 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e7)
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cX != -1 {
		ei = *(*int64)(unsafe.Add(a, uint32(b)+72))
		e9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		a5 = e9
		a6 = cX
		a7 = cW
		a8 = base.I32_wrap_i64(int64(uint64(ei) >> 32))
		a9 = base.I32_wrap_i64(ei)
		goto y
	}
	Fn2931(m, ag, a4, cW)
	a = m.M
	goto aY
bg:
	c6 = bJ
	goto z
bd:
	bM = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if bJ != bM {
		bK = bM
		goto bb
	}
	goto bg
be:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 22
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e8
	goto bf
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = am
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dB != 0 {
		goto bh
	}
	be = am
	au = 22
	bf = aZ
	bn = d9
p:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fR == 0 {
		goto F
	}
	if 9 < uint32(au) {
		goto F
	}
	if int32(1)<<(uint(au)%32)&888 != 0 {
		goto bi
	}
F:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fS
	gy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gz
	Fn284(m, b+24)
	a = m.M
	goto a
G:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gE
	Fn2937(m, b+64, b+128)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fT == 0 {
		goto bj
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gI
	bg = b + 108
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dZ = 0
	fV = m.G0
	o = fV - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fW + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	fX = Fn438(m, b+128, o+12)
	a = m.M
	if fX == dZ {
		goto bk
	}
	b9 = m.G1
	Fn223(m, b9+461977, 55, o+31, b9+524500, b9+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dC = -1
	fy = dB + dC
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fy)
	Fn2912(m, b+128, l1, br)
	a = m.M
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fA = fz + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fA)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dD != dC {
		fB = *(*int32)(unsafe.Add(a, uint32(b)+144))
		gw = *(*int64)(unsafe.Add(a, uint32(b)+136))
		be = fB
		au = dD
		bf = b0
		bn = gw
		goto p
	}
	z = b + 24
	bb = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if uint32(bb) < 9 {
		goto bl
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dE != bb {
		b1 = dE
		goto bm
	}
	Fn2935(m, z)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b1 = fC
bm:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b1 + 1
	fD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(fD+b1<<2))) = b0
bn:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b3) < uint32(dI) {
		goto bo
	}
	ai = b3
	aj = 3
	ak = al
d:
	be = ai
	au = aj
	bf = ak&255<<8 | 1
	bn = d9
	goto p
bl:
	dF = b + 28
	if bb == 8 {
		goto bp
	}
	b2 = b + 60
	dG = bb
	dH = dF
bq:
	*(*int32)(unsafe.Add(a, uint32(dH+dG<<2))) = b0
	fG = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fG + 1
	goto bn
bp:
	Fn2935(m, z)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b2 = dF
	dG = fE
	dH = fF
	goto bq
bo:
	dJ = b + 28
	dK = b3
	ar = dI
	as = al
br:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = dK
bs:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+at))))
	switch dM + -9 {
	case 0, 1, 4, 23:
		goto bt
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bu
	case 35:
		goto bv
	default:
	}
	if dM == 93 {
		goto bw
	}
bu:
	ai = at
	aj = 8
	ak = as
	goto d
bx:
	ai = b8
	aj = 3
	ak = aK
	goto d
H:
	if aK != 93 {
		goto by
	}
	ai = aJ
	aj = 19
	ak = as
	goto d
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = at + 1
	goto G
bv:
	bc = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bc
	dN = 6
	if uint32(ar) <= uint32(bc) {
		ai = bc
		aj = dN
		ak = as
		goto d
	}
	aJ = bc
bz:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dL+aJ))))
	dO = aK + -9
	if 23 < uint32(dO) {
		goto H
	}
	if int32(1)<<(uint(dO)%32)&8388627 == 0 {
		goto H
	}
	b5 = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if ar != b5 {
		aJ = b5
		goto bz
	}
	ai = ar
	aj = dN
	ak = as
	goto d
bA:
	ai = ar
	aj = 3
	ak = as
	goto d
bt:
	b4 = at + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b4
	if ar != b4 {
		at = b4
		goto bs
	}
	goto bA
by:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dP != 0 {
		goto bB
	}
	dS = aJ
	dT = 22
bC:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	be = dS
	au = dT
	bf = fL
	bn = gx
	goto p
bD:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bd) < 9 {
		goto bE
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dV != bd {
		b6 = dV
		goto bF
	}
	Fn2935(m, b+24)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = fM
bF:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(fN+b6<<2))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6 + 1
bG:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b8) < uint32(dY) {
		dK = b8
		ar = dY
		as = aK
		goto br
	}
	goto bx
bB:
	dQ = -1
	fH = dP + dQ
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fH)
	Fn2912(m, b+128, l1, aK)
	a = m.M
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fJ = fI + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fJ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dR == dQ {
		goto bD
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dS = fK
	dT = dR
	goto bC
bE:
	if bd != 8 {
		dW = bd
		b7 = b + 60
		dX = dJ
		goto bH
	}
	Fn2935(m, b+24)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dW = fO
	b7 = dJ
	dX = fP
bH:
	*(*int32)(unsafe.Add(a, uint32(dX+dW<<2))) = dU
	fQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fQ + 1
	goto bG
bi:
	Fn2936(m, b+128)
	a = m.M
	goto G
bj:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
bI:
	Fn659(m, b+128)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	fZ = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fZ
	goto a
bk:
	fY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = fY
	gJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bg)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = fU
	*(*int32)(unsafe.Add(a, uint32(bg))) = 2
	m.G0 = o + 32
	goto bI
ab:
	ca = L
	goto ac
l:
	av = 6
	aw = ca
	goto e
ad:
	d1 = 6
	goto ae
af:
	d2 = aY
	goto ag
V:
	cf = ae
	goto W
r:
	aL = 6
	aM = cf
	goto g
X:
	d4 = 6
	goto Y
Z:
	d5 = aW
	goto aa
P:
	ci = ac
	goto Q
q:
	aN = 6
	aO = ci
	goto f
R:
	d7 = 6
	goto S
T:
	d8 = aT
	goto U
}
func Fn2917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, ew, b, cr, ex, aT, aU, ac, aV, ay, ad, ey, aW, aX, ae, aY int32
	var az, af, ez, aA, aZ, ag, aB, aC, L, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, cs, ct, cu, cv, eK, eL, bq, a0, cw, eM, an, br, cx int32
	var cy, bs, eN, ah, eO, cz, eP, bt, eQ, eR, eS, cA, eT, ai, cB, eU int32
	var eV, cC, eW, bu, bv, j, eX, ao, cD, bw, cE, q, eY, k, cF, a1 int32
	var eZ, a2, e0, ap, e1, cG, bx, cH, cI, aD, cJ, e2, cK, e3, e4, cL int32
	var aE, a3, cM, by, bz, e5, bA, cN, cO, bB, cP, e6, e7, e8, e9, cQ int32
	var cR, fa, bC, l, fb, y, bD, aq, cS, ar, cT, bE, N, cU, bF, fc int32
	var fd, cV, bG, bH, cW, cX, a4, cY, fe, cZ, ff, fg, a5, bI, bJ, fh int32
	var bK, c0, c1, bL, c2, fi, fj, fk, fl, c3, c4, fm, bM, c5, fn, fo int32
	var fp, c6, fq, fr, c7, fs, ft, fu, c8, fv, fw, fx, fy, c9, fz, fA int32
	var da, db, fB, fC, dc, a6, a7, a8, a9, ba, dd, de, aF, aG, aH, aI int32
	var aJ, df, dg, bN, dh, bO, di, bP, bQ, dj, bR, dk, dl, bS, dm, dn int32
	var do, fD, fE, dp, dq, fF, bb, bT, dr, ds, dt, r, n, s, t, u int32
	var bU, du, bV, bW, bX, dv, dw, bY, dx, dy, bZ, dz, dA, dB, fG, fH int32
	var dC, dD, fI, fJ, dE, dF, fK, dG, dH, dI, fL, fM, dJ, b0, dK, fN int32
	var z, bc, dL, fO, b1, fP, dM, fQ, fR, b2, dN, dO, fS, b3, dP, dQ int32
	var dR, as, b4, at, dS, au, dT, b5, bd, dU, aK, aL, dV, b6, dW, fT int32
	var fU, dX, dY, fV, dZ, d0, fW, d1, be, d2, fX, b7, fY, fZ, f0, d3 int32
	var b8, d4, f1, b9, d5, aj, ak, al, bf, av, bg, f2, f3, f4, bh, f5 int32
	var d6, f6, o, f7, f8, ca, f9, ga, gb, O, d7, bi, d8, gc, cb, d9 int32
	var gd, ea, ge, gf, cc, cd, ce, gg, cf, gh, cg, gi, ch, gj, eb, ec int32
	var aw, ax, ci, ed, gk, cj, gl, ck, gm, ee, ef, aM, aN, cl, eg, gn int32
	var cm, gp, cn, gq, eh, ei, aO, aP int32
	var ej, gr, gs, aQ, aR, c, d, e, f, g, h, i, A, P, B, bj int64
	var ek, C, Q, el, D, R, v, E, bk, S, bl, em, F, T, en, G int64
	var U, w, V, H, W, I, X, x, Y, J, Z, K, aa, p, ab, gt int64
	var gu, gv, gw, gx, gy, gz, gA, bm, eo, ep, gB, gC, gD, gE, aS, eq int64
	var er, gF, co, gG, es, et, bn, cp, gH, cq, gI, eu, ev, bo, gJ, gK int64
	var bp, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	_, _, _, _, _, _ = ey, ez, eA, gj, gm, gq
	am = 0
	ej = 0
	ew = m.G0
	b = ew - 176
	m.G0 = b
	cr = l2 & 255
	switch cr + -91 {
	case 0:
		goto J
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto K
	case 11:
		goto L
	case 19:
		goto M
	case 25:
		goto N
	case 32:
		goto O
	default:
	}
	if cr == 34 {
		goto P
	}
K:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2939(m, l0, l1+12, l2, ex)
	a = m.M
a:
	m.G0 = b + 176
	return
i:
	if uint32(ac) < uint32(ad) {
		goto Q
	}
	cl = ac
R:
	if uint32(ad) <= uint32(ac) {
		goto r
	}
	eg = 10
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ac))))
	if gn != 117 {
		aO = eg
		aP = ac
		goto f
	}
	cm = aT + 2
	if uint32(ad) <= uint32(cm) {
		goto r
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aV+cm))))
	if gp != 108 {
		aO = eg
		aP = cm
		goto f
	}
	if uint32(ad) <= uint32(ay) {
		aO = 6
		aP = cl
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ay))))
	gq = base.B2i32(cn == 108)
	if cn == 108 {
		goto S
	}
	eh = 10
T:
	if cn == 108 {
		goto U
	}
	ei = ay
V:
	aO = eh
	aP = ei
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto a
j:
	if uint32(ae) < uint32(af) {
		goto W
	}
	ci = ae
X:
	if uint32(af) <= uint32(ae) {
		goto s
	}
	ed = 10
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aY+ae))))
	if gk != 114 {
		aM = ed
		aN = ae
		goto g
	}
	cj = aW + 2
	if uint32(af) <= uint32(cj) {
		goto s
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aY+cj))))
	if gl != 117 {
		aM = ed
		aN = cj
		goto g
	}
	if uint32(af) <= uint32(az) {
		aM = 6
		aN = ci
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aY+az))))
	gm = base.B2i32(ck == 101)
	if ck == 101 {
		goto Y
	}
	ee = 10
Z:
	if ck == 101 {
		goto aa
	}
	ef = az
ab:
	aM = ee
	aN = ef
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	goto a
k:
	if uint32(ag) < uint32(L) {
		goto ac
	}
	cd = ag
ad:
	if uint32(L) <= uint32(ag) {
		goto l
	}
	ce = 10
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ag))))
	if gg != 97 {
		aw = ce
		ax = ag
		goto e
	}
	cf = aA + 2
	if uint32(L) <= uint32(cf) {
		goto l
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cf))))
	if gh != 108 {
		aw = ce
		ax = cf
		goto e
	}
	cg = aA + 3
	if uint32(L) <= uint32(cg) {
		goto l
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cg))))
	if gi != 115 {
		aw = ce
		ax = cg
		goto e
	}
	if uint32(L) <= uint32(aC) {
		aw = 6
		ax = cd
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aC))))
	gj = base.B2i32(ch == 101)
	if ch == 101 {
		goto ae
	}
	eb = 10
af:
	if ch == 101 {
		goto ag
	}
	ec = aC
ah:
	aw = eb
	ax = ec
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	goto a
t:
	if d7&1 != 0 {
		goto ai
	}
	d8 = m.Env.PyUnicode_FromStringAndSize(m, bi, O)
	a = m.M
	if d8 != 0 {
		cc = d8
		goto m
	}
	gc = m.G1
	Fn167(m, gc+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if br != 93 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	fK = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fK
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	goto a
b:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bU == 0 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if du == 0 {
		goto ak
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gH = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = bV
	bX = bV + 8
	dv = du
	cq = (gH ^ -1) & -9187201950435737472
al:
	if cq != 0 {
		bZ = bW
		dz = bX
		bo = cq
		goto am
	}
	dw = bW
	bY = bX
an:
	dx = bY + 8
	dy = dw + -96
	gI = *(*int64)(unsafe.Add(a, uint32(bY)))
	eu = -9187201950435737472
	ev = gI & eu
	if ev == eu {
		dw = dy
		bY = dx
		goto an
	}
	bZ = dy
	dz = dx
	bo = ev ^ -9187201950435737472
am:
	dA = 0
	dB = bZ + (dA-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3))*12
	fG = *(*int32)(unsafe.Add(a, uint32(dB+-12)))
	if fG == dA {
		goto ao
	}
	fH = *(*int32)(unsafe.Add(a, uint32(dB+-8)))
	m.Env.Free(m, fH)
	a = m.M
ao:
	dC = dv + -1
	if dC != 0 {
		bW = bZ
		bX = dz
		dv = dC
		cq = (bo + -1) & bo
		goto al
	}
ak:
	dD = bU * 12 & -8
	if dD+bU == -25 {
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fI-dD+-16)
	a = m.M
v:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fJ == 0 {
		goto w
	}
	if 9 < uint32(n) {
		goto w
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dE {
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dF
	if dF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
x:
	r = dr
	n = ds
	s = dt
	t = base.I32_wrap_i64(int64(uint64(cp) >> 32))
	u = base.I32_wrap_i64(cp)
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bb
	dr = bb
	ds = bT
	cp = p
	dt = am
	goto x
ap:
	bb = ao
	bT = 17
	goto n
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == 0 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dh == 0 {
		goto aq
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gF = *(*int64)(unsafe.Add(a, uint32(bO)))
	di = dh
	bP = bO
	bQ = bO + 8
	co = (gF ^ -1) & -9187201950435737472
ar:
	if co != 0 {
		bS = bP
		dm = bQ
		bn = co
		goto as
	}
	dj = bP
	bR = bQ
at:
	dk = bR + 8
	dl = dj + -96
	gG = *(*int64)(unsafe.Add(a, uint32(bR)))
	es = -9187201950435737472
	et = gG & es
	if et == es {
		dj = dl
		bR = dk
		goto at
	}
	bS = dl
	dm = dk
	bn = et ^ -9187201950435737472
as:
	dn = 0
	do = bS + (dn-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bn)))>>3))*12
	fD = *(*int32)(unsafe.Add(a, uint32(do+-12)))
	if fD == dn {
		goto au
	}
	fE = *(*int32)(unsafe.Add(a, uint32(do+-8)))
	m.Env.Free(m, fE)
	a = m.M
au:
	dp = di + -1
	if dp != 0 {
		di = dp
		bP = bS
		bQ = dm
		co = (bn + -1) & bn
		goto ar
	}
aq:
	dq = bN * 12 & -8
	if dq+bN == -25 {
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fF-dq+-16)
	a = m.M
	goto h
y:
	if cD != 125 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao + 1
	goto o
p:
	df = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < df {
		r = aF
		n = aG
		s = aH
		t = aI
		u = aJ
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dg
	if dg != 0 {
		r = aF
		n = aG
		s = aH
		t = aI
		u = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	r = aF
	n = aG
	s = aH
	t = aI
	u = aJ
	goto b
z:
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dd {
		r = a6
		n = a7
		s = a8
		t = a9
		u = ba
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = de
	if de != 0 {
		r = a6
		n = a7
		s = a8
		t = a9
		u = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	r = a6
	n = a7
	s = a8
	t = a9
	u = ba
	goto b
A:
	a6 = dc
	a7 = 6
	a8 = a4
	a9 = aE
	ba = am
	goto z
av:
	fC = m.G1
	Fn167(m, fC+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fB = m.G1
	Fn167(m, fB+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	da = 0
	db = m.Env.PyList_New(m, da)
	a = m.M
	if db == da {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = db
	goto a
ay:
	fx = *(*int32)(unsafe.Add(a, uint32(aB+ag)))
	if fx != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aZ
	fy = m.G31
	c9 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < c9 {
		goto az
	}
	fz = m.G31
	*(*int32)(unsafe.Add(a, uint32(fz))) = c9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fA = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fA
	goto a
aA:
	c7 = aY + ae
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c7+2))))
	if fs|ft<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aX
	fu = m.G19
	c8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < c8 {
		goto aB
	}
	fv = m.G19
	*(*int32)(unsafe.Add(a, uint32(fv))) = c8 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fw = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fw
	goto a
aC:
	c5 = aV + ac
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c5+2))))
	if fn|fo<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	fp = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < c6 {
		goto aD
	}
	fq = m.G15
	*(*int32)(unsafe.Add(a, uint32(fq))) = c6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fr = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fr
	goto a
O:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto aw
	}
	eO = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[0])))
	if cz != 0 {
		bt = cz
		goto aE
	}
	eP = Fn267(m)
	a = m.M
	bt = eP
aE:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(bt)))
	cA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	if cA != 0 {
		ai = cA
		goto aF
	}
	eT = Fn268(m)
	a = m.M
	ai = eT
aF:
	cB = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, eS)
	a = m.M
	gr = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	aQ = *(*int64)(unsafe.Add(a, uint32(ai+8)))
	aR = aQ ^ base.I64_extend_i32_u(eV)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	P = (aR<<(uint(c)%64) | aR&d<<(uint(e)%64) | (aR&f<<(uint(g)%64) | aR&h<<(uint(i)%64)) | (int64(uint64(aQ)>>(uint(i)%64))&h | int64(uint64(aQ)>>(uint(g)%64))&f | (int64(uint64(aQ)>>(uint(e)%64))&d | int64(uint64(aQ)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	bj = P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64)))) ^ aR*B
	ek = *(*int64)(unsafe.Add(a, uint32(ai)+56))
	C = bj ^ ek
	Q = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	el = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	D = C*B ^ (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) ^ el
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	v = R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64)))) ^ D*B
	E = *(*int64)(unsafe.Add(a, uint32(ai)))
	bk = E ^ -1
	S = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bk
	bl = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(S<<(uint(c)%64)|S&d<<(uint(e)%64)|(S&f<<(uint(g)%64)|S&h<<(uint(i)%64))|(int64(uint64(S)>>(uint(i)%64))&h|int64(uint64(S)>>(uint(g)%64))&f|(int64(uint64(S)>>(uint(e)%64))&d|int64(uint64(S)>>(uint(c)%64))))^v*bl, v)
	em = *(*int64)(unsafe.Add(a, uint32(ai)+48))
	F = bj ^ em
	T = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	en = *(*int64)(unsafe.Add(a, uint32(ai)+40))
	G = F*B ^ (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))) ^ en
	U = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	w = U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64)))) ^ G*B
	V = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(V<<(uint(c)%64)|V&d<<(uint(e)%64)|(V&f<<(uint(g)%64)|V&h<<(uint(i)%64))|(int64(uint64(V)>>(uint(i)%64))&h|int64(uint64(V)>>(uint(g)%64))&f|(int64(uint64(V)>>(uint(e)%64))&d|int64(uint64(V)>>(uint(c)%64))))^w*bl, w)
	H = bj ^ en
	W = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	I = ek ^ (H*B ^ (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))))
	X = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	x = X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64)))) ^ I*B
	Y = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(Y<<(uint(c)%64)|Y&d<<(uint(e)%64)|(Y&f<<(uint(g)%64)|Y&h<<(uint(i)%64))|(int64(uint64(Y)>>(uint(i)%64))&h|int64(uint64(Y)>>(uint(g)%64))&f|(int64(uint64(Y)>>(uint(e)%64))&d|int64(uint64(Y)>>(uint(c)%64))))^x*bl, x)
	J = bj ^ el
	Z = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	K = em ^ (J*B ^ (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))))
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * A
	p = aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64)))) ^ K*B
	ab = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ab<<(uint(c)%64)|ab&d<<(uint(e)%64)|(ab&f<<(uint(g)%64)|ab&h<<(uint(i)%64))|(int64(uint64(ab)>>(uint(i)%64))&h|int64(uint64(ab)>>(uint(g)%64))&f|(int64(uint64(ab)>>(uint(e)%64))&d|int64(uint64(ab)>>(uint(c)%64))))^p*bl, p)
	cC = 4
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bu = eW + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) <= uint32(bu) {
		bb = bu
		bT = cC
		goto n
	}
	j = l1 + 12
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = bu
aG:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(eX+ao))))
	bw = cD + -9
	if 25 < uint32(bw) {
		goto y
	}
	if int32(1)<<(uint(bw)%32)&8388627 != 0 {
		goto aH
	}
	if bw != 25 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao
	cE = 48
	q = b + cE
	eY = m.G0
	k = eY - cE
	m.G0 = k
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cF, a1, eZ, l1, 0)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gu
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if e0 != 1 {
		goto aI
	}
	gv = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gw
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a2
B:
	m.G0 = k + 48
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ != -1 {
		dr = cI
		ds = cJ
		cp = bm
		dt = aD
		goto x
	}
	if aD == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bm
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(bm), base.I32_wrap_i64(int64(uint64(bm)>>32)), e2)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cK == -1 {
		goto aJ
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = e3
	n = cK
	s = e4
	t = base.I32_wrap_i64(int64(uint64(eo) >> 32))
	u = base.I32_wrap_i64(eo)
	goto b
J:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = eL + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(a0) <= uint32(bq) {
		bs = bq
		goto aK
	}
	cw = b + 100
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = bq
aL:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(eM+an))))
	cx = br + -9
	if 23 < uint32(cx) {
		goto u
	}
	if int32(1)<<(uint(cx)%32)&8388627 == 0 {
		goto u
	}
	cy = an + 1
	if a0 != cy {
		an = cy
		goto aL
	}
	bs = a0
aK:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eN != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
P:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+112, eB, eC, eD, l1, base.B2i32(eE == 2))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eF != 0 {
		goto aM
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eJ
	O = eH
	d7 = eG
	bi = eI
	goto t
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aZ = aA + 5
	ag = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = aA + 4
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eA = base.B2i32(uint32(L) <= uint32(aC))
	if uint32(L) <= uint32(aC) {
		goto k
	}
	if uint32(ag) <= uint32(aZ) {
		goto ay
	}
	goto k
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aX = aW + 4
	ae = aW + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = aW + 3
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ez = base.B2i32(uint32(af) <= uint32(az))
	if uint32(af) <= uint32(az) {
		goto j
	}
	if uint32(ae) <= uint32(aX) {
		goto aA
	}
	goto j
M:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aU = aT + 4
	ac = aT + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aT + 3
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ey = base.B2i32(uint32(ad) <= uint32(ay))
	if uint32(ad) <= uint32(ay) {
		goto i
	}
	if uint32(ac) <= uint32(aU) {
		goto aC
	}
	goto i
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cv == -1 {
		O = ct
		d7 = cs
		bi = cu
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv
	goto a
aJ:
	aE = l1 + 24
	a3 = Fn2929(m, aE, b+160)
	a = m.M
	cM = 6
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(by) < uint32(bz) {
		goto aN
	}
	aF = by
	aG = cM
	aH = aD
	aI = aE
	aJ = am
	goto p
aO:
	bb = bv
	bT = cC
	goto n
aH:
	cL = ao + 1
	if bv != cL {
		ao = cL
		goto aG
	}
	goto aO
aI:
	gx = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gy
	if uint32(a1) <= uint32(a2) {
		bx = a2
		goto C
	}
	ap = a2
aP:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cF+ap))))
	switch e1 + -9 {
	case 0, 1, 4, 23:
		goto aQ
	default:
	case 49:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cH = ap
aS:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cH
	goto B
aR:
	gz = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cH = bx
	goto aS
aT:
	bx = a1
	goto C
aQ:
	cG = ap + 1
	if a1 != cG {
		ap = cG
		goto aP
	}
	goto aT
aN:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = by
aU:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e5+bA))))
	cO = cN + -9
	if 23 < uint32(cO) {
		goto aV
	}
	if int32(1)<<(uint(cO)%32)&8388627 != 0 {
		goto aW
	}
aV:
	bB = b + 48
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cP == 0 {
		goto aX
	}
	e6 = cP + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e6)
	Fn2917(m, bB, l1, cN)
	a = m.M
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e8 = e7 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e8)
aY:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cR != -1 {
		ep = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fa = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aF = fa
		aG = cR
		aH = cQ
		aI = base.I32_wrap_i64(int64(uint64(ep) >> 32))
		aJ = base.I32_wrap_i64(ep)
		goto p
	}
	Fn2931(m, ah, a3, cQ)
	a = m.M
aZ:
	l = b + 48
	fb = m.G0
	y = fb - 32
	m.G0 = y
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aq) <= uint32(bD) {
		cW = bD
		goto D
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = bD
a0:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+ar))))
	switch cT + -9 {
	case 0, 1, 4, 23:
		goto a1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a2
	case 35:
		goto a3
	default:
	}
	if cT == 125 {
		goto a4
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = y + 32
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cY == -1 {
		goto a5
	}
	r = cX
	n = cY
	s = a4
	t = base.I32_wrap_i64(int64(uint64(aS) >> 32))
	u = base.I32_wrap_i64(aS)
	goto b
a6:
	aF = bz
	aG = cM
	aH = aD
	aI = aE
	aJ = am
	goto p
aW:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aU
	}
	goto a6
aX:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = e9
	goto aY
E:
	if cU == 125 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a8:
	cW = aq
	goto D
a1:
	bH = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if aq != bH {
		ar = bH
		goto a0
	}
	goto a8
a4:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar + 1
	goto c
a3:
	bE = ar + 1
	if uint32(aq) <= uint32(bE) {
		bG = bE
		goto F
	}
	N = bE
a9:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS+N))))
	bF = cU + -9
	if 25 < uint32(bF) {
		goto E
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto ba
	}
	if bF != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	Fn2928(m, y+12, j, l1)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if fc != -1 {
		fd = *(*int32)(unsafe.Add(a, uint32(y)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = fd
		gB = *(*int64)(unsafe.Add(a, uint32(y)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gB
		gC = *(*int64)(unsafe.Add(a, uint32(y)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gC
		goto c
	}
	gD = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
bb:
	bG = aq
	goto F
ba:
	cV = N + 1
	if uint32(cV) < uint32(aq) {
		N = cV
		goto a9
	}
	goto bb
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
a5:
	if a4 == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aS
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(aS), base.I32_wrap_i64(int64(uint64(aS)>>32)), fe)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cZ != -1 {
		eq = *(*int64)(unsafe.Add(a, uint32(b)+56))
		ff = *(*int32)(unsafe.Add(a, uint32(b)+64))
		fg = *(*int32)(unsafe.Add(a, uint32(b)+52))
		r = ff
		n = cZ
		s = fg
		t = base.I32_wrap_i64(int64(uint64(eq) >> 32))
		u = base.I32_wrap_i64(eq)
		goto b
	}
	a5 = Fn2929(m, aE, b+8)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(bI) < uint32(bJ)) {
		dc = bI
		goto A
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = bI
bc:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(fh+bK))))
	c1 = c0 + -9
	if 23 < uint32(c1) {
		goto bd
	}
	if int32(1)<<(uint(c1)%32)&8388627 != 0 {
		goto be
	}
bd:
	bL = b + 48
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if c2 == 0 {
		goto bf
	}
	fi = c2 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fi)
	Fn2917(m, bL, l1, c0)
	a = m.M
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fk = fj + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fk)
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c4 != -1 {
		er = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fm = *(*int32)(unsafe.Add(a, uint32(b)+64))
		a6 = fm
		a7 = c4
		a8 = c3
		a9 = base.I32_wrap_i64(int64(uint64(er) >> 32))
		ba = base.I32_wrap_i64(er)
		goto z
	}
	Fn2931(m, ah, a5, c3)
	a = m.M
	goto aZ
bh:
	dc = bJ
	goto A
be:
	bM = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if bJ != bM {
		bK = bM
		goto bc
	}
	goto bh
bf:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 22
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = fl
	goto bg
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dH != 0 {
		goto bi
	}
	bf = an
	av = 22
	bg = a0
	bp = ej
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f2 == 0 {
		goto G
	}
	if 9 < uint32(av) {
		goto G
	}
	if int32(1)<<(uint(av)%32)&888 != 0 {
		goto bj
	}
G:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f3
	gL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	Fn284(m, b+8)
	a = m.M
	goto a
H:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gR
	Fn2937(m, b+48, b+112)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f4 == 0 {
		goto bk
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gV
	bh = b + 92
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d6 = 0
	f6 = m.G0
	o = f6 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	f7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f7 + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	f8 = Fn438(m, b+112, o+12)
	a = m.M
	if f8 == d6 {
		goto bl
	}
	ca = m.G1
	Fn223(m, ca+461977, 55, o+31, ca+524500, ca+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dI = -1
	fL = dH + dI
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fL)
	Fn2917(m, b+112, l1, br)
	a = m.M
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dJ = fM + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dJ)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dK != dI {
		fN = *(*int32)(unsafe.Add(a, uint32(b)+128))
		gJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bf = fN
		av = dK
		bg = b0
		bp = gJ
		goto q
	}
	z = b + 8
	bc = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if uint32(bc) < 9 {
		goto bm
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dL != bc {
		b1 = dL
		goto bn
	}
	Fn2935(m, z)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b1 = fO
bn:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b1 + 1
	fP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(fP+b1<<2))) = b0
bo:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b3) < uint32(dP) {
		goto bp
	}
	aj = b3
	ak = 3
	al = am
d:
	bf = aj
	av = ak
	bg = al&255<<8 | 1
	bp = ej
	goto q
bm:
	dM = b + 12
	if bc == 8 {
		goto bq
	}
	b2 = b + 44
	dN = bc
	dO = dM
br:
	*(*int32)(unsafe.Add(a, uint32(dO+dN<<2))) = b0
	fS = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fS + 1
	goto bo
bq:
	Fn2935(m, z)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b2 = dM
	dN = fQ
	dO = fR
	goto br
bp:
	dQ = b + 12
	dR = b3
	as = dP
	b4 = dJ
	at = am
bs:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = dR
bt:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+au))))
	switch dT + -9 {
	case 0, 1, 4, 23:
		goto bu
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bv
	case 35:
		goto bw
	default:
	}
	if dT == 93 {
		goto bx
	}
bv:
	aj = au
	ak = 8
	al = at
	goto d
by:
	aj = b9
	ak = 3
	al = aL
	goto d
I:
	if aL != 93 {
		goto bz
	}
	aj = aK
	ak = 19
	al = at
	goto d
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au + 1
	goto H
bw:
	bd = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bd
	dU = 6
	if uint32(as) <= uint32(bd) {
		aj = bd
		ak = dU
		al = at
		goto d
	}
	aK = bd
bA:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(dS+aK))))
	dV = aL + -9
	if 23 < uint32(dV) {
		goto I
	}
	if int32(1)<<(uint(dV)%32)&8388627 == 0 {
		goto I
	}
	b6 = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b6
	if as != b6 {
		aK = b6
		goto bA
	}
	aj = as
	ak = dU
	al = at
	goto d
bB:
	aj = as
	ak = 3
	al = at
	goto d
bu:
	b5 = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if as != b5 {
		au = b5
		goto bt
	}
	goto bB
bz:
	if b4&255 != 0 {
		goto bC
	}
	dZ = aK
	d0 = 22
bD:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bf = dZ
	av = d0
	bg = fW
	bp = gK
	goto q
bE:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(be) < 9 {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d2 != be {
		b7 = d2
		goto bG
	}
	Fn2935(m, b+8)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b7 = fX
bG:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fY+b7<<2))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7 + 1
bH:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b9) < uint32(d5) {
		dR = b9
		as = d5
		b4 = dX
		at = aL
		goto bs
	}
	goto by
bC:
	dW = -1
	fT = b4 + dW
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fT)
	Fn2917(m, b+112, l1, aL)
	a = m.M
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dX = fU + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dY == dW {
		goto bE
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dZ = fV
	d0 = dY
	goto bD
bF:
	if be != 8 {
		d3 = be
		b8 = b + 44
		d4 = dQ
		goto bI
	}
	Fn2935(m, b+8)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = fZ
	b8 = dQ
	d4 = f0
bI:
	*(*int32)(unsafe.Add(a, uint32(d4+d3<<2))) = d1
	f1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = f1 + 1
	goto bH
bj:
	Fn2936(m, b+112)
	a = m.M
	goto H
bk:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gb
	goto a
bJ:
	Fn659(m, b+112)
	a = m.M
	gX = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	ga = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ga
	goto a
bl:
	f9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = f9
	gW = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bh)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(bh))) = 2
	m.G0 = o + 32
	goto bJ
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cc
	goto a
ai:
	if uint32(O) < 2 {
		goto bK
	}
	cb = m.Env.PyUnicode_New(m, O, int32(127))
	a = m.M
	if cb == 0 {
		goto bL
	}
	d9 = m.Env.PyUnicode_DATA(m, cb)
	a = m.M
	if O == 0 {
		goto bM
	}
	base.MemoryCopy(m, d9, bi, O)
bM:
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+O))) = uint8(gd)
	cc = cb
	goto m
bL:
	gf = m.G1
	Fn167(m, gf+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ea = m.Env.PyUnicode_FromStringAndSize(m, bi, O)
	a = m.M
	if ea != 0 {
		cc = ea
		goto m
	}
	ge = m.G1
	Fn167(m, ge+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cd = L
	goto ad
l:
	aw = 6
	ax = cd
	goto e
ae:
	eb = 6
	goto af
ag:
	ec = aZ
	goto ah
W:
	ci = af
	goto X
s:
	aM = 6
	aN = ci
	goto g
Y:
	ee = 6
	goto Z
aa:
	ef = aX
	goto ab
Q:
	cl = ad
	goto R
r:
	aO = 6
	aP = cl
	goto f
S:
	eh = 6
	goto T
U:
	ei = aU
	goto V
}
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, ew, b, cr, ex, aT, aU, ac, aV, ay, ad, ey, aW, aX, ae, aY int32
	var az, af, ez, aA, aZ, ag, aB, aC, L, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, cs, ct, cu, cv, eK, eL, bq, a0, cw, eM, an, br, cx int32
	var cy, bs, eN, ah, eO, cz, eP, bt, eQ, eR, eS, cA, eT, ai, cB, eU int32
	var eV, cC, eW, bu, bv, j, eX, ao, cD, bw, cE, q, eY, k, cF, a1 int32
	var eZ, a2, e0, ap, e1, cG, bx, cH, cI, aD, cJ, e2, cK, e3, e4, cL int32
	var aE, a3, cM, by, bz, e5, bA, cN, cO, bB, cP, e6, e7, e8, e9, cQ int32
	var cR, fa, bC, l, fb, y, bD, aq, cS, ar, cT, bE, N, cU, bF, fc int32
	var fd, cV, bG, bH, cW, cX, a4, cY, fe, cZ, ff, fg, a5, bI, bJ, fh int32
	var bK, c0, c1, bL, c2, fi, fj, fk, fl, c3, c4, fm, bM, c5, fn, fo int32
	var fp, c6, fq, fr, c7, fs, ft, fu, c8, fv, fw, fx, fy, c9, fz, fA int32
	var da, db, fB, fC, dc, a6, a7, a8, a9, ba, dd, de, aF, aG, aH, aI int32
	var aJ, df, dg, bN, dh, bO, di, bP, bQ, dj, bR, dk, dl, bS, dm, dn int32
	var do, fD, fE, dp, dq, fF, bb, bT, dr, ds, dt, r, n, s, t, u int32
	var bU, du, bV, bW, bX, dv, dw, bY, dx, dy, bZ, dz, dA, dB, fG, fH int32
	var dC, dD, fI, fJ, dE, dF, fK, dG, dH, dI, fL, fM, dJ, b0, dK, fN int32
	var z, bc, dL, fO, b1, fP, dM, fQ, fR, b2, dN, dO, fS, b3, dP, dQ int32
	var dR, as, b4, at, dS, au, dT, b5, bd, dU, aK, aL, dV, b6, dW, fT int32
	var fU, dX, dY, fV, dZ, d0, fW, d1, be, d2, fX, b7, fY, fZ, f0, d3 int32
	var b8, d4, f1, b9, d5, aj, ak, al, bf, av, bg, f2, f3, f4, bh, f5 int32
	var d6, f6, o, f7, f8, ca, f9, ga, gb, O, d7, bi, d8, gc, cb, d9 int32
	var gd, ea, ge, gf, cc, cd, ce, gg, cf, gh, cg, gi, ch, gj, eb, ec int32
	var aw, ax, ci, ed, gk, cj, gl, ck, gm, ee, ef, aM, aN, cl, eg, gn int32
	var cm, gp, cn, gq, eh, ei, aO, aP int32
	var ej, gr, gs, aQ, aR, c, d, e, f, g, h, i, A, P, B, bj int64
	var ek, C, Q, el, D, R, v, E, bk, S, bl, em, F, T, en, G int64
	var U, w, V, H, W, I, X, x, Y, J, Z, K, aa, p, ab, gt int64
	var gu, gv, gw, gx, gy, gz, gA, bm, eo, ep, gB, gC, gD, gE, aS, eq int64
	var er, gF, co, gG, es, et, bn, cp, gH, cq, gI, eu, ev, bo, gJ, gK int64
	var bp, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	_, _, _, _, _, _ = ey, ez, eA, gj, gm, gq
	am = 0
	ej = 0
	ew = m.G0
	b = ew - 176
	m.G0 = b
	cr = l2 & 255
	switch cr + -91 {
	case 0:
		goto J
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto K
	case 11:
		goto L
	case 19:
		goto M
	case 25:
		goto N
	case 32:
		goto O
	default:
	}
	if cr == 34 {
		goto P
	}
K:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2941(m, l0, l1+12, l2, ex)
	a = m.M
a:
	m.G0 = b + 176
	return
i:
	if uint32(ac) < uint32(ad) {
		goto Q
	}
	cl = ac
R:
	if uint32(ad) <= uint32(ac) {
		goto r
	}
	eg = 10
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ac))))
	if gn != 117 {
		aO = eg
		aP = ac
		goto f
	}
	cm = aT + 2
	if uint32(ad) <= uint32(cm) {
		goto r
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aV+cm))))
	if gp != 108 {
		aO = eg
		aP = cm
		goto f
	}
	if uint32(ad) <= uint32(ay) {
		aO = 6
		aP = cl
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ay))))
	gq = base.B2i32(cn == 108)
	if cn == 108 {
		goto S
	}
	eh = 10
T:
	if cn == 108 {
		goto U
	}
	ei = ay
V:
	aO = eh
	aP = ei
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto a
j:
	if uint32(ae) < uint32(af) {
		goto W
	}
	ci = ae
X:
	if uint32(af) <= uint32(ae) {
		goto s
	}
	ed = 10
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aY+ae))))
	if gk != 114 {
		aM = ed
		aN = ae
		goto g
	}
	cj = aW + 2
	if uint32(af) <= uint32(cj) {
		goto s
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aY+cj))))
	if gl != 117 {
		aM = ed
		aN = cj
		goto g
	}
	if uint32(af) <= uint32(az) {
		aM = 6
		aN = ci
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aY+az))))
	gm = base.B2i32(ck == 101)
	if ck == 101 {
		goto Y
	}
	ee = 10
Z:
	if ck == 101 {
		goto aa
	}
	ef = az
ab:
	aM = ee
	aN = ef
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	goto a
k:
	if uint32(ag) < uint32(L) {
		goto ac
	}
	cd = ag
ad:
	if uint32(L) <= uint32(ag) {
		goto l
	}
	ce = 10
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ag))))
	if gg != 97 {
		aw = ce
		ax = ag
		goto e
	}
	cf = aA + 2
	if uint32(L) <= uint32(cf) {
		goto l
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cf))))
	if gh != 108 {
		aw = ce
		ax = cf
		goto e
	}
	cg = aA + 3
	if uint32(L) <= uint32(cg) {
		goto l
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cg))))
	if gi != 115 {
		aw = ce
		ax = cg
		goto e
	}
	if uint32(L) <= uint32(aC) {
		aw = 6
		ax = cd
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aC))))
	gj = base.B2i32(ch == 101)
	if ch == 101 {
		goto ae
	}
	eb = 10
af:
	if ch == 101 {
		goto ag
	}
	ec = aC
ah:
	aw = eb
	ax = ec
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	goto a
t:
	if d7&1 != 0 {
		goto ai
	}
	d8 = m.Env.PyUnicode_FromStringAndSize(m, bi, O)
	a = m.M
	if d8 != 0 {
		cc = d8
		goto m
	}
	gc = m.G1
	Fn167(m, gc+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if br != 93 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	fK = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fK
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	goto a
b:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bU == 0 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if du == 0 {
		goto ak
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gH = *(*int64)(unsafe.Add(a, uint32(bV)))
	bW = bV
	bX = bV + 8
	dv = du
	cq = (gH ^ -1) & -9187201950435737472
al:
	if cq != 0 {
		bZ = bW
		dz = bX
		bo = cq
		goto am
	}
	dw = bW
	bY = bX
an:
	dx = bY + 8
	dy = dw + -96
	gI = *(*int64)(unsafe.Add(a, uint32(bY)))
	eu = -9187201950435737472
	ev = gI & eu
	if ev == eu {
		dw = dy
		bY = dx
		goto an
	}
	bZ = dy
	dz = dx
	bo = ev ^ -9187201950435737472
am:
	dA = 0
	dB = bZ + (dA-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3))*12
	fG = *(*int32)(unsafe.Add(a, uint32(dB+-12)))
	if fG == dA {
		goto ao
	}
	fH = *(*int32)(unsafe.Add(a, uint32(dB+-8)))
	m.Env.Free(m, fH)
	a = m.M
ao:
	dC = dv + -1
	if dC != 0 {
		bW = bZ
		bX = dz
		dv = dC
		cq = (bo + -1) & bo
		goto al
	}
ak:
	dD = bU * 12 & -8
	if dD+bU == -25 {
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fI-dD+-16)
	a = m.M
v:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fJ == 0 {
		goto w
	}
	if 9 < uint32(n) {
		goto w
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dE {
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dF
	if dF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
x:
	r = dr
	n = ds
	s = dt
	t = base.I32_wrap_i64(int64(uint64(cp) >> 32))
	u = base.I32_wrap_i64(cp)
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bb
	dr = bb
	ds = bT
	cp = p
	dt = am
	goto x
ap:
	bb = ao
	bT = 17
	goto n
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == 0 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dh == 0 {
		goto aq
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gF = *(*int64)(unsafe.Add(a, uint32(bO)))
	di = dh
	bP = bO
	bQ = bO + 8
	co = (gF ^ -1) & -9187201950435737472
ar:
	if co != 0 {
		bS = bP
		dm = bQ
		bn = co
		goto as
	}
	dj = bP
	bR = bQ
at:
	dk = bR + 8
	dl = dj + -96
	gG = *(*int64)(unsafe.Add(a, uint32(bR)))
	es = -9187201950435737472
	et = gG & es
	if et == es {
		dj = dl
		bR = dk
		goto at
	}
	bS = dl
	dm = dk
	bn = et ^ -9187201950435737472
as:
	dn = 0
	do = bS + (dn-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bn)))>>3))*12
	fD = *(*int32)(unsafe.Add(a, uint32(do+-12)))
	if fD == dn {
		goto au
	}
	fE = *(*int32)(unsafe.Add(a, uint32(do+-8)))
	m.Env.Free(m, fE)
	a = m.M
au:
	dp = di + -1
	if dp != 0 {
		di = dp
		bP = bS
		bQ = dm
		co = (bn + -1) & bn
		goto ar
	}
aq:
	dq = bN * 12 & -8
	if dq+bN == -25 {
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fF-dq+-16)
	a = m.M
	goto h
y:
	if cD != 125 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao + 1
	goto o
p:
	df = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < df {
		r = aF
		n = aG
		s = aH
		t = aI
		u = aJ
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dg
	if dg != 0 {
		r = aF
		n = aG
		s = aH
		t = aI
		u = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	r = aF
	n = aG
	s = aH
	t = aI
	u = aJ
	goto b
z:
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dd {
		r = a6
		n = a7
		s = a8
		t = a9
		u = ba
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = de
	if de != 0 {
		r = a6
		n = a7
		s = a8
		t = a9
		u = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	r = a6
	n = a7
	s = a8
	t = a9
	u = ba
	goto b
A:
	a6 = dc
	a7 = 6
	a8 = a4
	a9 = aE
	ba = am
	goto z
av:
	fC = m.G1
	Fn167(m, fC+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fB = m.G1
	Fn167(m, fB+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	da = 0
	db = m.Env.PyList_New(m, da)
	a = m.M
	if db == da {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = db
	goto a
ay:
	fx = *(*int32)(unsafe.Add(a, uint32(aB+ag)))
	if fx != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aZ
	fy = m.G31
	c9 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < c9 {
		goto az
	}
	fz = m.G31
	*(*int32)(unsafe.Add(a, uint32(fz))) = c9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fA = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fA
	goto a
aA:
	c7 = aY + ae
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c7+2))))
	if fs|ft<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aX
	fu = m.G19
	c8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < c8 {
		goto aB
	}
	fv = m.G19
	*(*int32)(unsafe.Add(a, uint32(fv))) = c8 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fw = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fw
	goto a
aC:
	c5 = aV + ac
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(c5+2))))
	if fn|fo<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	fp = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < c6 {
		goto aD
	}
	fq = m.G15
	*(*int32)(unsafe.Add(a, uint32(fq))) = c6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fr = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fr
	goto a
O:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto aw
	}
	eO = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[0])))
	if cz != 0 {
		bt = cz
		goto aE
	}
	eP = Fn267(m)
	a = m.M
	bt = eP
aE:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(bt)))
	cA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	if cA != 0 {
		ai = cA
		goto aF
	}
	eT = Fn268(m)
	a = m.M
	ai = eT
aF:
	cB = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, eS)
	a = m.M
	gr = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	aQ = *(*int64)(unsafe.Add(a, uint32(ai+8)))
	aR = aQ ^ base.I64_extend_i32_u(eV)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	A = -6364136223846793006
	P = (aR<<(uint(c)%64) | aR&d<<(uint(e)%64) | (aR&f<<(uint(g)%64) | aR&h<<(uint(i)%64)) | (int64(uint64(aQ)>>(uint(i)%64))&h | int64(uint64(aQ)>>(uint(g)%64))&f | (int64(uint64(aQ)>>(uint(e)%64))&d | int64(uint64(aQ)>>(uint(c)%64))))) * A
	B = 3278503208170049880
	bj = P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64)))) ^ aR*B
	ek = *(*int64)(unsafe.Add(a, uint32(ai)+56))
	C = bj ^ ek
	Q = (C<<(uint(c)%64) | C&d<<(uint(e)%64) | (C&f<<(uint(g)%64) | C&h<<(uint(i)%64)) | (int64(uint64(C)>>(uint(i)%64))&h | int64(uint64(C)>>(uint(g)%64))&f | (int64(uint64(C)>>(uint(e)%64))&d | int64(uint64(C)>>(uint(c)%64))))) * A
	el = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	D = C*B ^ (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) ^ el
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * A
	v = R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64)))) ^ D*B
	E = *(*int64)(unsafe.Add(a, uint32(ai)))
	bk = E ^ -1
	S = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bk
	bl = E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(S<<(uint(c)%64)|S&d<<(uint(e)%64)|(S&f<<(uint(g)%64)|S&h<<(uint(i)%64))|(int64(uint64(S)>>(uint(i)%64))&h|int64(uint64(S)>>(uint(g)%64))&f|(int64(uint64(S)>>(uint(e)%64))&d|int64(uint64(S)>>(uint(c)%64))))^v*bl, v)
	em = *(*int64)(unsafe.Add(a, uint32(ai)+48))
	F = bj ^ em
	T = (F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))) * A
	en = *(*int64)(unsafe.Add(a, uint32(ai)+40))
	G = F*B ^ (T<<(uint(c)%64) | T&d<<(uint(e)%64) | (T&f<<(uint(g)%64) | T&h<<(uint(i)%64)) | (int64(uint64(T)>>(uint(i)%64))&h | int64(uint64(T)>>(uint(g)%64))&f | (int64(uint64(T)>>(uint(e)%64))&d | int64(uint64(T)>>(uint(c)%64))))) ^ en
	U = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * A
	w = U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64)))) ^ G*B
	V = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(V<<(uint(c)%64)|V&d<<(uint(e)%64)|(V&f<<(uint(g)%64)|V&h<<(uint(i)%64))|(int64(uint64(V)>>(uint(i)%64))&h|int64(uint64(V)>>(uint(g)%64))&f|(int64(uint64(V)>>(uint(e)%64))&d|int64(uint64(V)>>(uint(c)%64))))^w*bl, w)
	H = bj ^ en
	W = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * A
	I = ek ^ (H*B ^ (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))))
	X = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * A
	x = X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64)))) ^ I*B
	Y = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(Y<<(uint(c)%64)|Y&d<<(uint(e)%64)|(Y&f<<(uint(g)%64)|Y&h<<(uint(i)%64))|(int64(uint64(Y)>>(uint(i)%64))&h|int64(uint64(Y)>>(uint(g)%64))&f|(int64(uint64(Y)>>(uint(e)%64))&d|int64(uint64(Y)>>(uint(c)%64))))^x*bl, x)
	J = bj ^ el
	Z = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * A
	K = em ^ (J*B ^ (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))))
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * A
	p = aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64)))) ^ K*B
	ab = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ab<<(uint(c)%64)|ab&d<<(uint(e)%64)|(ab&f<<(uint(g)%64)|ab&h<<(uint(i)%64))|(int64(uint64(ab)>>(uint(i)%64))&h|int64(uint64(ab)>>(uint(g)%64))&f|(int64(uint64(ab)>>(uint(e)%64))&d|int64(uint64(ab)>>(uint(c)%64))))^p*bl, p)
	cC = 4
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bu = eW + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bv) <= uint32(bu) {
		bb = bu
		bT = cC
		goto n
	}
	j = l1 + 12
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = bu
aG:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(eX+ao))))
	bw = cD + -9
	if 25 < uint32(bw) {
		goto y
	}
	if int32(1)<<(uint(bw)%32)&8388627 != 0 {
		goto aH
	}
	if bw != 25 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao
	cE = 48
	q = b + cE
	eY = m.G0
	k = eY - cE
	m.G0 = k
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cF, a1, eZ, l1, 0)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gu
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if e0 != 1 {
		goto aI
	}
	gv = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gw
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a2
B:
	m.G0 = k + 48
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ != -1 {
		dr = cI
		ds = cJ
		cp = bm
		dt = aD
		goto x
	}
	if aD == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bm
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(bm), base.I32_wrap_i64(int64(uint64(bm)>>32)), e2)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cK == -1 {
		goto aJ
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = e3
	n = cK
	s = e4
	t = base.I32_wrap_i64(int64(uint64(eo) >> 32))
	u = base.I32_wrap_i64(eo)
	goto b
J:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = eL + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(a0) <= uint32(bq) {
		bs = bq
		goto aK
	}
	cw = b + 100
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = bq
aL:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(eM+an))))
	cx = br + -9
	if 23 < uint32(cx) {
		goto u
	}
	if int32(1)<<(uint(cx)%32)&8388627 == 0 {
		goto u
	}
	cy = an + 1
	if a0 != cy {
		an = cy
		goto aL
	}
	bs = a0
aK:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eN != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
P:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+112, eB, eC, eD, l1, base.B2i32(eE == 2))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eF != 0 {
		goto aM
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eJ
	O = eH
	d7 = eG
	bi = eI
	goto t
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aZ = aA + 5
	ag = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = aA + 4
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eA = base.B2i32(uint32(L) <= uint32(aC))
	if uint32(L) <= uint32(aC) {
		goto k
	}
	if uint32(ag) <= uint32(aZ) {
		goto ay
	}
	goto k
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aX = aW + 4
	ae = aW + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = aW + 3
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ez = base.B2i32(uint32(af) <= uint32(az))
	if uint32(af) <= uint32(az) {
		goto j
	}
	if uint32(ae) <= uint32(aX) {
		goto aA
	}
	goto j
M:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aU = aT + 4
	ac = aT + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aT + 3
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ey = base.B2i32(uint32(ad) <= uint32(ay))
	if uint32(ad) <= uint32(ay) {
		goto i
	}
	if uint32(ac) <= uint32(aU) {
		goto aC
	}
	goto i
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cv == -1 {
		O = ct
		d7 = cs
		bi = cu
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv
	goto a
aJ:
	aE = l1 + 24
	a3 = Fn2929(m, aE, b+160)
	a = m.M
	cM = 6
	by = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(by) < uint32(bz) {
		goto aN
	}
	aF = by
	aG = cM
	aH = aD
	aI = aE
	aJ = am
	goto p
aO:
	bb = bv
	bT = cC
	goto n
aH:
	cL = ao + 1
	if bv != cL {
		ao = cL
		goto aG
	}
	goto aO
aI:
	gx = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gy
	if uint32(a1) <= uint32(a2) {
		bx = a2
		goto C
	}
	ap = a2
aP:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cF+ap))))
	switch e1 + -9 {
	case 0, 1, 4, 23:
		goto aQ
	default:
	case 49:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cH = ap
aS:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cH
	goto B
aR:
	gz = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cH = bx
	goto aS
aT:
	bx = a1
	goto C
aQ:
	cG = ap + 1
	if a1 != cG {
		ap = cG
		goto aP
	}
	goto aT
aN:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = by
aU:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(e5+bA))))
	cO = cN + -9
	if 23 < uint32(cO) {
		goto aV
	}
	if int32(1)<<(uint(cO)%32)&8388627 != 0 {
		goto aW
	}
aV:
	bB = b + 48
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cP == 0 {
		goto aX
	}
	e6 = cP + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e6)
	Fn2918(m, bB, l1, cN)
	a = m.M
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e8 = e7 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e8)
aY:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cR != -1 {
		ep = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fa = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aF = fa
		aG = cR
		aH = cQ
		aI = base.I32_wrap_i64(int64(uint64(ep) >> 32))
		aJ = base.I32_wrap_i64(ep)
		goto p
	}
	Fn2931(m, ah, a3, cQ)
	a = m.M
aZ:
	l = b + 48
	fb = m.G0
	y = fb - 32
	m.G0 = y
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aq) <= uint32(bD) {
		cW = bD
		goto D
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = bD
a0:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+ar))))
	switch cT + -9 {
	case 0, 1, 4, 23:
		goto a1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a2
	case 35:
		goto a3
	default:
	}
	if cT == 125 {
		goto a4
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = y + 32
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cY == -1 {
		goto a5
	}
	r = cX
	n = cY
	s = a4
	t = base.I32_wrap_i64(int64(uint64(aS) >> 32))
	u = base.I32_wrap_i64(aS)
	goto b
a6:
	aF = bz
	aG = cM
	aH = aD
	aI = aE
	aJ = am
	goto p
aW:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aU
	}
	goto a6
aX:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = e9
	goto aY
E:
	if cU == 125 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a8:
	cW = aq
	goto D
a1:
	bH = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if aq != bH {
		ar = bH
		goto a0
	}
	goto a8
a4:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar + 1
	goto c
a3:
	bE = ar + 1
	if uint32(aq) <= uint32(bE) {
		bG = bE
		goto F
	}
	N = bE
a9:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cS+N))))
	bF = cU + -9
	if 25 < uint32(bF) {
		goto E
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto ba
	}
	if bF != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	Fn2928(m, y+12, j, l1)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if fc != -1 {
		fd = *(*int32)(unsafe.Add(a, uint32(y)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = fd
		gB = *(*int64)(unsafe.Add(a, uint32(y)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gB
		gC = *(*int64)(unsafe.Add(a, uint32(y)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gC
		goto c
	}
	gD = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
bb:
	bG = aq
	goto F
ba:
	cV = N + 1
	if uint32(cV) < uint32(aq) {
		N = cV
		goto a9
	}
	goto bb
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	goto c
a5:
	if a4 == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aS
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(aS), base.I32_wrap_i64(int64(uint64(aS)>>32)), fe)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cZ != -1 {
		eq = *(*int64)(unsafe.Add(a, uint32(b)+56))
		ff = *(*int32)(unsafe.Add(a, uint32(b)+64))
		fg = *(*int32)(unsafe.Add(a, uint32(b)+52))
		r = ff
		n = cZ
		s = fg
		t = base.I32_wrap_i64(int64(uint64(eq) >> 32))
		u = base.I32_wrap_i64(eq)
		goto b
	}
	a5 = Fn2929(m, aE, b+8)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(bI) < uint32(bJ)) {
		dc = bI
		goto A
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = bI
bc:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(fh+bK))))
	c1 = c0 + -9
	if 23 < uint32(c1) {
		goto bd
	}
	if int32(1)<<(uint(c1)%32)&8388627 != 0 {
		goto be
	}
bd:
	bL = b + 48
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if c2 == 0 {
		goto bf
	}
	fi = c2 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fi)
	Fn2918(m, bL, l1, c0)
	a = m.M
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fk = fj + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fk)
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c4 != -1 {
		er = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fm = *(*int32)(unsafe.Add(a, uint32(b)+64))
		a6 = fm
		a7 = c4
		a8 = c3
		a9 = base.I32_wrap_i64(int64(uint64(er) >> 32))
		ba = base.I32_wrap_i64(er)
		goto z
	}
	Fn2931(m, ah, a5, c3)
	a = m.M
	goto aZ
bh:
	dc = bJ
	goto A
be:
	bM = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bM
	if bJ != bM {
		bK = bM
		goto bc
	}
	goto bh
bf:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 22
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = fl
	goto bg
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dH != 0 {
		goto bi
	}
	bf = an
	av = 22
	bg = a0
	bp = ej
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if f2 == 0 {
		goto G
	}
	if 9 < uint32(av) {
		goto G
	}
	if int32(1)<<(uint(av)%32)&888 != 0 {
		goto bj
	}
G:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f3
	gL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	Fn284(m, b+8)
	a = m.M
	goto a
H:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gR
	Fn2937(m, b+48, b+112)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f4 == 0 {
		goto bk
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gV
	bh = b + 92
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d6 = 0
	f6 = m.G0
	o = f6 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d6
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	f7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f7 + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	f8 = Fn438(m, b+112, o+12)
	a = m.M
	if f8 == d6 {
		goto bl
	}
	ca = m.G1
	Fn223(m, ca+461977, 55, o+31, ca+524500, ca+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dI = -1
	fL = dH + dI
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fL)
	Fn2918(m, b+112, l1, br)
	a = m.M
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dJ = fM + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dJ)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dK != dI {
		fN = *(*int32)(unsafe.Add(a, uint32(b)+128))
		gJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bf = fN
		av = dK
		bg = b0
		bp = gJ
		goto q
	}
	z = b + 8
	bc = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if uint32(bc) < 9 {
		goto bm
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dL != bc {
		b1 = dL
		goto bn
	}
	Fn2935(m, z)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b1 = fO
bn:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b1 + 1
	fP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(fP+b1<<2))) = b0
bo:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b3) < uint32(dP) {
		goto bp
	}
	aj = b3
	ak = 3
	al = am
d:
	bf = aj
	av = ak
	bg = al&255<<8 | 1
	bp = ej
	goto q
bm:
	dM = b + 12
	if bc == 8 {
		goto bq
	}
	b2 = b + 44
	dN = bc
	dO = dM
br:
	*(*int32)(unsafe.Add(a, uint32(dO+dN<<2))) = b0
	fS = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fS + 1
	goto bo
bq:
	Fn2935(m, z)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b2 = dM
	dN = fQ
	dO = fR
	goto br
bp:
	dQ = b + 12
	dR = b3
	as = dP
	b4 = dJ
	at = am
bs:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = dR
bt:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+au))))
	switch dT + -9 {
	case 0, 1, 4, 23:
		goto bu
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bv
	case 35:
		goto bw
	default:
	}
	if dT == 93 {
		goto bx
	}
bv:
	aj = au
	ak = 8
	al = at
	goto d
by:
	aj = b9
	ak = 3
	al = aL
	goto d
I:
	if aL != 93 {
		goto bz
	}
	aj = aK
	ak = 19
	al = at
	goto d
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au + 1
	goto H
bw:
	bd = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bd
	dU = 6
	if uint32(as) <= uint32(bd) {
		aj = bd
		ak = dU
		al = at
		goto d
	}
	aK = bd
bA:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(dS+aK))))
	dV = aL + -9
	if 23 < uint32(dV) {
		goto I
	}
	if int32(1)<<(uint(dV)%32)&8388627 == 0 {
		goto I
	}
	b6 = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b6
	if as != b6 {
		aK = b6
		goto bA
	}
	aj = as
	ak = dU
	al = at
	goto d
bB:
	aj = as
	ak = 3
	al = at
	goto d
bu:
	b5 = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if as != b5 {
		au = b5
		goto bt
	}
	goto bB
bz:
	if b4&255 != 0 {
		goto bC
	}
	dZ = aK
	d0 = 22
bD:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bf = dZ
	av = d0
	bg = fW
	bp = gK
	goto q
bE:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(be) < 9 {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d2 != be {
		b7 = d2
		goto bG
	}
	Fn2935(m, b+8)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b7 = fX
bG:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fY+b7<<2))) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7 + 1
bH:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b9) < uint32(d5) {
		dR = b9
		as = d5
		b4 = dX
		at = aL
		goto bs
	}
	goto by
bC:
	dW = -1
	fT = b4 + dW
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fT)
	Fn2918(m, b+112, l1, aL)
	a = m.M
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dX = fU + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dY == dW {
		goto bE
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dZ = fV
	d0 = dY
	goto bD
bF:
	if be != 8 {
		d3 = be
		b8 = b + 44
		d4 = dQ
		goto bI
	}
	Fn2935(m, b+8)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = fZ
	b8 = dQ
	d4 = f0
bI:
	*(*int32)(unsafe.Add(a, uint32(d4+d3<<2))) = d1
	f1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = f1 + 1
	goto bH
bj:
	Fn2936(m, b+112)
	a = m.M
	goto H
bk:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gb
	goto a
bJ:
	Fn659(m, b+112)
	a = m.M
	gX = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	ga = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ga
	goto a
bl:
	f9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = f9
	gW = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bh)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(bh))) = 2
	m.G0 = o + 32
	goto bJ
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cc
	goto a
ai:
	if uint32(O) < 2 {
		goto bK
	}
	cb = m.Env.PyUnicode_New(m, O, int32(127))
	a = m.M
	if cb == 0 {
		goto bL
	}
	d9 = m.Env.PyUnicode_DATA(m, cb)
	a = m.M
	if O == 0 {
		goto bM
	}
	base.MemoryCopy(m, d9, bi, O)
bM:
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+O))) = uint8(gd)
	cc = cb
	goto m
bL:
	gf = m.G1
	Fn167(m, gf+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ea = m.Env.PyUnicode_FromStringAndSize(m, bi, O)
	a = m.M
	if ea != 0 {
		cc = ea
		goto m
	}
	ge = m.G1
	Fn167(m, ge+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cd = L
	goto ad
l:
	aw = 6
	ax = cd
	goto e
ae:
	eb = 6
	goto af
ag:
	ec = aZ
	goto ah
W:
	ci = af
	goto X
s:
	aM = 6
	aN = ci
	goto g
Y:
	ee = 6
	goto Z
aa:
	ef = aX
	goto ab
Q:
	cl = ad
	goto R
r:
	aO = 6
	aP = cl
	goto f
S:
	eh = 6
	goto T
U:
	ei = aU
	goto V
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, ev, b, cq, ew, aS, aT, ad, aU, ay, ae, ex, aV, aW, af, aX int32
	var az, ag, ey, aA, aY, ah, aB, aC, N, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, cr, cs, ct, cu, eJ, eK, br, aZ, cv, eL, an, bs, cw int32
	var cx, bt, eM, ai, eN, cy, eO, bu, eP, eQ, eR, cz, eS, aj, cA, eT int32
	var eU, cB, eV, bv, bw, j, eW, ao, cC, bx, cD, q, eX, k, cE, a0 int32
	var eY, a1, eZ, ap, e0, cF, by, cG, cH, aD, cI, a2, cJ, e1, e2, cK int32
	var a3, cL, bz, e3, bA, cM, cN, bB, cO, e4, e5, e6, e7, cP, cQ, e8 int32
	var bC, l, e9, z, bD, aq, cR, ar, cS, bE, O, cT, bF, fa, fb, cU int32
	var bG, bH, cV, cW, a4, cX, a5, cY, fc, fd, a6, bI, fe, bJ, cZ, c0 int32
	var bK, c1, ff, fg, fh, fi, c2, c3, fj, bL, c4, fk, fl, fm, c5, fn int32
	var fo, c6, fp, fq, fr, c7, fs, ft, fu, fv, c8, fw, fx, c9, da, fy int32
	var fz, db, a7, a8, a9, ba, bb, dc, dd, aE, aF, aG, aH, aI, de, df int32
	var bM, dg, bN, dh, bO, bP, di, bQ, dj, dk, bR, dl, dm, dn, fA, fB int32
	var do, dp, fC, bc, bS, dq, dr, ds, r, n, s, t, u, bT, dt, bU int32
	var bV, bW, du, dv, bX, dw, dx, bY, dy, dz, dA, fD, fE, dB, dC, fF int32
	var fG, dD, dE, fH, dF, dG, dH, fI, fJ, dI, bZ, dJ, fK, A, bd, dK int32
	var fL, b0, fM, dL, fN, fO, b1, dM, dN, fP, b2, dO, dP, dQ, as, b3 int32
	var at, dR, au, dS, b4, be, dT, aJ, aK, dU, b5, dV, fQ, fR, dW, dX int32
	var fS, dY, dZ, fT, d0, bf, d1, fU, b6, fV, fW, fX, d2, b7, d3, fY int32
	var b8, d4, ak, al, am, bg, av, bh, fZ, f0, f1, bi, f2, d5, f3, o int32
	var f4, f5, b9, f6, f7, f8, P, d6, bj, d7, f9, ca, d8, ga, d9, gb int32
	var gc, cb, cc, cd, gd, ce, ge, cf, gf, cg, gg, ea, eb, aw, ax, ch int32
	var ec, gh, ci, gi, cj, gj, ed, ee, aL, aM, ck, ef, gk, cl, gl, cm int32
	var gm, eg, eh, aN, aO int32
	var ei, gn, gp, aP, aQ, c, d, e, f, g, h, i, B, Q, C, bk int64
	var ej, D, R, ek, E, S, v, F, bl, T, bm, el, G, U, em, H int64
	var V, w, W, I, X, J, Y, x, Z, K, aa, L, ab, p, ac, gq int64
	var gr, gs, gt, gu, gv, gw, gx, bn, en, eo, gy, gz, gA, gB, aR, ep int64
	var eq, gC, cn, gD, er, es, bo, co, gE, cp, gF, et, eu, bp, gG, gH int64
	var bq, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	_, _, _, _, _, _ = ex, ey, ez, gg, gj, gm
	y = 0
	ei = 0
	ev = m.G0
	b = ev - 176
	m.G0 = b
	cq = l2 & 255
	switch cq + -91 {
	case 0:
		goto J
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto K
	case 11:
		goto L
	case 19:
		goto M
	case 25:
		goto N
	case 32:
		goto O
	default:
	}
	if cq == 34 {
		goto P
	}
K:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2926(m, l0, l1+12, l2, ew)
	a = m.M
a:
	m.G0 = b + 176
	return
i:
	if uint32(ad) < uint32(ae) {
		goto Q
	}
	ck = ad
R:
	if uint32(ae) <= uint32(ad) {
		goto r
	}
	ef = 10
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ad))))
	if gk != 117 {
		aN = ef
		aO = ad
		goto f
	}
	cl = aS + 2
	if uint32(ae) <= uint32(cl) {
		goto r
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aU+cl))))
	if gl != 108 {
		aN = ef
		aO = cl
		goto f
	}
	if uint32(ae) <= uint32(ay) {
		aN = 6
		aO = ck
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ay))))
	gm = base.B2i32(cm == 108)
	if cm == 108 {
		goto S
	}
	eg = 10
T:
	if cm == 108 {
		goto U
	}
	eh = ay
V:
	aN = eg
	aO = eh
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
j:
	if uint32(af) < uint32(ag) {
		goto W
	}
	ch = af
X:
	if uint32(ag) <= uint32(af) {
		goto s
	}
	ec = 10
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aX+af))))
	if gh != 114 {
		aL = ec
		aM = af
		goto g
	}
	ci = aV + 2
	if uint32(ag) <= uint32(ci) {
		goto s
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ci))))
	if gi != 117 {
		aL = ec
		aM = ci
		goto g
	}
	if uint32(ag) <= uint32(az) {
		aL = 6
		aM = ch
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aX+az))))
	gj = base.B2i32(cj == 101)
	if cj == 101 {
		goto Y
	}
	ed = 10
Z:
	if cj == 101 {
		goto aa
	}
	ee = az
ab:
	aL = ed
	aM = ee
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	goto a
k:
	if uint32(ah) < uint32(N) {
		goto ac
	}
	cc = ah
ad:
	if uint32(N) <= uint32(ah) {
		goto l
	}
	cd = 10
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ah))))
	if gd != 97 {
		aw = cd
		ax = ah
		goto e
	}
	ce = aA + 2
	if uint32(N) <= uint32(ce) {
		goto l
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ce))))
	if ge != 108 {
		aw = cd
		ax = ce
		goto e
	}
	cf = aA + 3
	if uint32(N) <= uint32(cf) {
		goto l
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cf))))
	if gf != 115 {
		aw = cd
		ax = cf
		goto e
	}
	if uint32(N) <= uint32(aC) {
		aw = 6
		ax = cc
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aC))))
	gg = base.B2i32(cg == 101)
	if cg == 101 {
		goto ae
	}
	ea = 10
af:
	if cg == 101 {
		goto ag
	}
	eb = aC
ah:
	aw = ea
	ax = eb
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	goto a
t:
	if d6&1 != 0 {
		goto ai
	}
	d7 = m.Env.PyUnicode_FromStringAndSize(m, bj, P)
	a = m.M
	if d7 != 0 {
		cb = d7
		goto m
	}
	f9 = m.G1
	Fn167(m, f9+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if bs != 93 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	fH = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fH
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	goto a
b:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bT == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dt == 0 {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gE = *(*int64)(unsafe.Add(a, uint32(bU)))
	bV = bU
	bW = bU + 8
	du = dt
	cp = (gE ^ -1) & -9187201950435737472
al:
	if cp != 0 {
		bY = bV
		dy = bW
		bp = cp
		goto am
	}
	dv = bV
	bX = bW
an:
	dw = bX + 8
	dx = dv + -96
	gF = *(*int64)(unsafe.Add(a, uint32(bX)))
	et = -9187201950435737472
	eu = gF & et
	if eu == et {
		dv = dx
		bX = dw
		goto an
	}
	bY = dx
	dy = dw
	bp = eu ^ -9187201950435737472
am:
	dz = 0
	dA = bY + (dz-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3))*12
	fD = *(*int32)(unsafe.Add(a, uint32(dA+-12)))
	if fD == dz {
		goto ao
	}
	fE = *(*int32)(unsafe.Add(a, uint32(dA+-8)))
	m.Env.Free(m, fE)
	a = m.M
ao:
	dB = du + -1
	if dB != 0 {
		bV = bY
		bW = dy
		du = dB
		cp = (bp + -1) & bp
		goto al
	}
ak:
	dC = bT * 12 & -8
	if dC+bT == -25 {
		goto v
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fF-dC+-16)
	a = m.M
v:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fG == 0 {
		goto w
	}
	if 9 < uint32(n) {
		goto w
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
x:
	r = dq
	n = dr
	s = ds
	t = base.I32_wrap_i64(int64(uint64(co) >> 32))
	u = base.I32_wrap_i64(co)
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bc
	dq = bc
	dr = bS
	co = p
	ds = y
	goto x
ap:
	bc = ao
	bS = 17
	goto n
o:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dg == 0 {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gC = *(*int64)(unsafe.Add(a, uint32(bN)))
	dh = dg
	bO = bN
	bP = bN + 8
	cn = (gC ^ -1) & -9187201950435737472
ar:
	if cn != 0 {
		bR = bO
		dl = bP
		bo = cn
		goto as
	}
	di = bO
	bQ = bP
at:
	dj = bQ + 8
	dk = di + -96
	gD = *(*int64)(unsafe.Add(a, uint32(bQ)))
	er = -9187201950435737472
	es = gD & er
	if es == er {
		di = dk
		bQ = dj
		goto at
	}
	bR = dk
	dl = dj
	bo = es ^ -9187201950435737472
as:
	dm = 0
	dn = bR + (dm-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3))*12
	fA = *(*int32)(unsafe.Add(a, uint32(dn+-12)))
	if fA == dm {
		goto au
	}
	fB = *(*int32)(unsafe.Add(a, uint32(dn+-8)))
	m.Env.Free(m, fB)
	a = m.M
au:
	do = dh + -1
	if do != 0 {
		dh = do
		bO = bR
		bP = dl
		cn = (bo + -1) & bo
		goto ar
	}
aq:
	dp = bM * 12 & -8
	if dp+bM == -25 {
		goto h
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fC-dp+-16)
	a = m.M
	goto h
y:
	if cC != 125 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao + 1
	goto o
p:
	de = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < de {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = df
	if df != 0 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	r = aE
	n = aF
	s = aG
	t = aH
	u = aI
	goto b
z:
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dc {
		r = a7
		n = a8
		s = a9
		t = ba
		u = bb
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dd
	if dd != 0 {
		r = a7
		n = a8
		s = a9
		t = ba
		u = bb
		goto b
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	r = a7
	n = a8
	s = a9
	t = ba
	u = bb
	goto b
A:
	a7 = db
	a8 = 6
	a9 = a4
	ba = y
	bb = y
	goto z
av:
	fz = m.G1
	Fn167(m, fz+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fy = m.G1
	Fn167(m, fy+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	c9 = 0
	da = m.Env.PyList_New(m, c9)
	a = m.M
	if da == c9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = da
	goto a
ay:
	fu = *(*int32)(unsafe.Add(a, uint32(aB+ah)))
	if fu != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aY
	fv = m.G31
	c8 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < c8 {
		goto az
	}
	fw = m.G31
	*(*int32)(unsafe.Add(a, uint32(fw))) = c8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fx = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fx
	goto a
aA:
	c6 = aX + af
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c6+2))))
	if fp|fq<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aW
	fr = m.G19
	c7 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < c7 {
		goto aB
	}
	fs = m.G19
	*(*int32)(unsafe.Add(a, uint32(fs))) = c7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ft = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ft
	goto a
aC:
	c4 = aU + ad
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c4+2))))
	if fk|fl<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT
	fm = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < c5 {
		goto aD
	}
	fn = m.G15
	*(*int32)(unsafe.Add(a, uint32(fn))) = c5 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fo = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fo
	goto a
O:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		goto aw
	}
	eN = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[0])))
	if cy != 0 {
		bu = cy
		goto aE
	}
	eO = Fn267(m)
	a = m.M
	bu = eO
aE:
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bu)))
	cz = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	if cz != 0 {
		aj = cz
		goto aF
	}
	eS = Fn268(m)
	a = m.M
	aj = eS
aF:
	cA = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	eU = m.T0[eT].(func(*base.Module, int32) int32)(m, eR)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gp
	aP = *(*int64)(unsafe.Add(a, uint32(aj+8)))
	aQ = aP ^ base.I64_extend_i32_u(eU)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	B = -6364136223846793006
	Q = (aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))) * B
	C = 3278503208170049880
	bk = Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64)))) ^ aQ*C
	ej = *(*int64)(unsafe.Add(a, uint32(aj)+56))
	D = bk ^ ej
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * B
	ek = *(*int64)(unsafe.Add(a, uint32(aj)+32))
	E = D*C ^ (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) ^ ek
	S = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * B
	v = S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64)))) ^ E*C
	F = *(*int64)(unsafe.Add(a, uint32(aj)))
	bl = F ^ -1
	T = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bl
	bm = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(T<<(uint(c)%64)|T&d<<(uint(e)%64)|(T&f<<(uint(g)%64)|T&h<<(uint(i)%64))|(int64(uint64(T)>>(uint(i)%64))&h|int64(uint64(T)>>(uint(g)%64))&f|(int64(uint64(T)>>(uint(e)%64))&d|int64(uint64(T)>>(uint(c)%64))))^v*bm, v)
	el = *(*int64)(unsafe.Add(a, uint32(aj)+48))
	G = bk ^ el
	U = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * B
	em = *(*int64)(unsafe.Add(a, uint32(aj)+40))
	H = G*C ^ (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))) ^ em
	V = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * B
	w = V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64)))) ^ H*C
	W = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(W<<(uint(c)%64)|W&d<<(uint(e)%64)|(W&f<<(uint(g)%64)|W&h<<(uint(i)%64))|(int64(uint64(W)>>(uint(i)%64))&h|int64(uint64(W)>>(uint(g)%64))&f|(int64(uint64(W)>>(uint(e)%64))&d|int64(uint64(W)>>(uint(c)%64))))^w*bm, w)
	I = bk ^ em
	X = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * B
	J = ej ^ (I*C ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))))
	Y = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * B
	x = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ J*C
	Z = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^x*bm, x)
	K = bk ^ ek
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * B
	L = el ^ (K*C ^ (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))))
	ab = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * B
	p = ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64)))) ^ L*C
	ac = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ac<<(uint(c)%64)|ac&d<<(uint(e)%64)|(ac&f<<(uint(g)%64)|ac&h<<(uint(i)%64))|(int64(uint64(ac)>>(uint(i)%64))&h|int64(uint64(ac)>>(uint(g)%64))&f|(int64(uint64(ac)>>(uint(e)%64))&d|int64(uint64(ac)>>(uint(c)%64))))^p*bm, p)
	cB = 4
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = eV + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bw) <= uint32(bv) {
		bc = bv
		bS = cB
		goto n
	}
	j = l1 + 12
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = bv
aG:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eW+ao))))
	bx = cC + -9
	if 25 < uint32(bx) {
		goto y
	}
	if int32(1)<<(uint(bx)%32)&8388627 != 0 {
		goto aH
	}
	if bx != 25 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao
	cD = 48
	q = b + cD
	eX = m.G0
	k = eX - cD
	m.G0 = k
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cE, a0, eY, l1, 0)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gr
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if eZ != 1 {
		goto aI
	}
	gs = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gt
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a1
B:
	m.G0 = k + 48
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cI != -1 {
		dq = cH
		dr = cI
		co = bn
		ds = aD
		goto x
	}
	if aD == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bn
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(bn), base.I32_wrap_i64(int64(uint64(bn)>>32)), a2)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ == -1 {
		goto aJ
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = e1
	n = cJ
	s = e2
	t = base.I32_wrap_i64(int64(uint64(en) >> 32))
	u = base.I32_wrap_i64(en)
	goto b
J:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	br = eK + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aZ) <= uint32(br) {
		bt = br
		goto aK
	}
	cv = b + 100
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = br
aL:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(eL+an))))
	cw = bs + -9
	if 23 < uint32(cw) {
		goto u
	}
	if int32(1)<<(uint(cw)%32)&8388627 == 0 {
		goto u
	}
	cx = an + 1
	if aZ != cx {
		an = cx
		goto aL
	}
	bt = aZ
aK:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bt
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eM != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
P:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+112, eA, eB, eC, l1, base.B2i32(eD == 2))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE != 0 {
		goto aM
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eI
	P = eG
	d6 = eF
	bj = eH
	goto t
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = aA + 5
	ah = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = aA + 4
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ez = base.B2i32(uint32(N) <= uint32(aC))
	if uint32(N) <= uint32(aC) {
		goto k
	}
	if uint32(ah) <= uint32(aY) {
		goto ay
	}
	goto k
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = aV + 4
	af = aV + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = aV + 3
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ey = base.B2i32(uint32(ag) <= uint32(az))
	if uint32(ag) <= uint32(az) {
		goto j
	}
	if uint32(af) <= uint32(aW) {
		goto aA
	}
	goto j
M:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = aS + 4
	ad = aS + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aS + 3
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ex = base.B2i32(uint32(ae) <= uint32(ay))
	if uint32(ae) <= uint32(ay) {
		goto i
	}
	if uint32(ad) <= uint32(aT) {
		goto aC
	}
	goto i
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == -1 {
		P = cs
		d6 = cr
		bj = ct
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	goto a
aJ:
	a3 = Fn2953(m, b+160)
	a = m.M
	cL = 6
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(a2) < uint32(bz) {
		goto aN
	}
	aE = a2
	aF = cL
	aG = aD
	aH = y
	aI = y
	goto p
aO:
	bc = bw
	bS = cB
	goto n
aH:
	cK = ao + 1
	if bw != cK {
		ao = cK
		goto aG
	}
	goto aO
aI:
	gu = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gv
	if uint32(a0) <= uint32(a1) {
		by = a1
		goto C
	}
	ap = a1
aP:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cE+ap))))
	switch e0 + -9 {
	case 0, 1, 4, 23:
		goto aQ
	default:
	case 49:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cG = ap
aS:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cG
	goto B
aR:
	gw = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cG = by
	goto aS
aT:
	by = a0
	goto C
aQ:
	cF = ap + 1
	if a0 != cF {
		ap = cF
		goto aP
	}
	goto aT
aN:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = a2
aU:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e3+bA))))
	cN = cM + -9
	if 23 < uint32(cN) {
		goto aV
	}
	if int32(1)<<(uint(cN)%32)&8388627 != 0 {
		goto aW
	}
aV:
	bB = b + 48
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cO == 0 {
		goto aX
	}
	e4 = cO + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e4)
	Fn2922(m, bB, l1, cM)
	a = m.M
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e6 = e5 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e6)
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cQ != -1 {
		eo = *(*int64)(unsafe.Add(a, uint32(b)+56))
		e8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aE = e8
		aF = cQ
		aG = cP
		aH = base.I32_wrap_i64(int64(uint64(eo) >> 32))
		aI = base.I32_wrap_i64(eo)
		goto p
	}
	Fn2931(m, ai, a3, cP)
	a = m.M
aZ:
	l = b + 48
	e9 = m.G0
	z = e9 - 32
	m.G0 = z
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aq) <= uint32(bD) {
		cV = bD
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = bD
a0:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+ar))))
	switch cS + -9 {
	case 0, 1, 4, 23:
		goto a1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a2
	case 35:
		goto a3
	default:
	}
	if cS == 125 {
		goto a4
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = z + 32
	cW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cX == -1 {
		goto a5
	}
	r = cW
	n = cX
	s = a4
	t = base.I32_wrap_i64(int64(uint64(aR) >> 32))
	u = base.I32_wrap_i64(aR)
	goto b
a6:
	aE = bz
	aF = cL
	aG = aD
	aH = y
	aI = y
	goto p
aW:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aU
	}
	goto a6
aX:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = e7
	goto aY
E:
	if cT == 125 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a8:
	cV = aq
	goto D
a1:
	bH = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if aq != bH {
		ar = bH
		goto a0
	}
	goto a8
a4:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar + 1
	goto c
a3:
	bE = ar + 1
	if uint32(aq) <= uint32(bE) {
		bG = bE
		goto F
	}
	O = bE
a9:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cR+O))))
	bF = cT + -9
	if 25 < uint32(bF) {
		goto E
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto ba
	}
	if bF != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	Fn2928(m, z+12, j, l1)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if fa != -1 {
		fb = *(*int32)(unsafe.Add(a, uint32(z)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = fb
		gy = *(*int64)(unsafe.Add(a, uint32(z)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gy
		gz = *(*int64)(unsafe.Add(a, uint32(z)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gz
		goto c
	}
	gA = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
bb:
	bG = aq
	goto F
ba:
	cU = O + 1
	if uint32(cU) < uint32(aq) {
		O = cU
		goto a9
	}
	goto bb
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	goto c
a5:
	if a4 == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aR
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(aR), base.I32_wrap_i64(int64(uint64(aR)>>32)), a5)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cY != -1 {
		ep = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fc = *(*int32)(unsafe.Add(a, uint32(b)+64))
		fd = *(*int32)(unsafe.Add(a, uint32(b)+52))
		r = fc
		n = cY
		s = fd
		t = base.I32_wrap_i64(int64(uint64(ep) >> 32))
		u = base.I32_wrap_i64(ep)
		goto b
	}
	a6 = Fn2953(m, b+8)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a5) < uint32(bI)) {
		db = a5
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = a5
bc:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(fe+bJ))))
	c0 = cZ + -9
	if 23 < uint32(c0) {
		goto bd
	}
	if int32(1)<<(uint(c0)%32)&8388627 != 0 {
		goto be
	}
bd:
	bK = b + 48
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if c1 == 0 {
		goto bf
	}
	ff = c1 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(ff)
	Fn2922(m, bK, l1, cZ)
	a = m.M
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fh = fg + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fh)
bg:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c3 != -1 {
		eq = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fj = *(*int32)(unsafe.Add(a, uint32(b)+64))
		a7 = fj
		a8 = c3
		a9 = c2
		ba = base.I32_wrap_i64(int64(uint64(eq) >> 32))
		bb = base.I32_wrap_i64(eq)
		goto z
	}
	Fn2931(m, ai, a6, c2)
	a = m.M
	goto aZ
bh:
	db = bI
	goto A
be:
	bL = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bL
	if bI != bL {
		bJ = bL
		goto bc
	}
	goto bh
bf:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 22
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = fi
	goto bg
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dG != 0 {
		goto bi
	}
	bg = an
	av = 22
	bh = aZ
	bq = ei
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fZ == 0 {
		goto G
	}
	if 9 < uint32(av) {
		goto G
	}
	if int32(1)<<(uint(av)%32)&888 != 0 {
		goto bj
	}
G:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f0
	gI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gJ
	Fn284(m, b+8)
	a = m.M
	goto a
H:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gO
	Fn2937(m, b+48, b+112)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f1 == 0 {
		goto bk
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gS
	bi = b + 92
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d5 = 0
	f3 = m.G0
	o = f3 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d5
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f4 + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	f5 = Fn438(m, b+112, o+12)
	a = m.M
	if f5 == d5 {
		goto bl
	}
	b9 = m.G1
	Fn223(m, b9+461977, 55, o+31, b9+524500, b9+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dH = -1
	fI = dG + dH
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fI)
	Fn2922(m, b+112, l1, bs)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dI = fJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dI)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dJ != dH {
		fK = *(*int32)(unsafe.Add(a, uint32(b)+128))
		gG = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bg = fK
		av = dJ
		bh = bZ
		bq = gG
		goto q
	}
	A = b + 8
	bd = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if uint32(bd) < 9 {
		goto bm
	}
	dK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dK != bd {
		b0 = dK
		goto bn
	}
	Fn2935(m, A)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = fL
bn:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b0 + 1
	fM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(fM+b0<<2))) = bZ
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b2) < uint32(dO) {
		goto bp
	}
	ak = b2
	al = 3
	am = y
d:
	bg = ak
	av = al
	bh = am&255<<8 | 1
	bq = ei
	goto q
bm:
	dL = b + 12
	if bd == 8 {
		goto bq
	}
	b1 = b + 44
	dM = bd
	dN = dL
br:
	*(*int32)(unsafe.Add(a, uint32(dN+dM<<2))) = bZ
	fP = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = fP + 1
	goto bo
bq:
	Fn2935(m, A)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b1 = dL
	dM = fN
	dN = fO
	goto br
bp:
	dP = b + 12
	dQ = b2
	as = dO
	b3 = dI
	at = y
bs:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = dQ
bt:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+au))))
	switch dS + -9 {
	case 0, 1, 4, 23:
		goto bu
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bv
	case 35:
		goto bw
	default:
	}
	if dS == 93 {
		goto bx
	}
bv:
	ak = au
	al = 8
	am = at
	goto d
by:
	ak = b8
	al = 3
	am = aK
	goto d
I:
	if aK != 93 {
		goto bz
	}
	ak = aJ
	al = 19
	am = at
	goto d
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au + 1
	goto H
bw:
	be = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	dT = 6
	if uint32(as) <= uint32(be) {
		ak = be
		al = dT
		am = at
		goto d
	}
	aJ = be
bA:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dR+aJ))))
	dU = aK + -9
	if 23 < uint32(dU) {
		goto I
	}
	if int32(1)<<(uint(dU)%32)&8388627 == 0 {
		goto I
	}
	b5 = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if as != b5 {
		aJ = b5
		goto bA
	}
	ak = as
	al = dT
	am = at
	goto d
bB:
	ak = as
	al = 3
	am = at
	goto d
bu:
	b4 = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b4
	if as != b4 {
		au = b4
		goto bt
	}
	goto bB
bz:
	if b3&255 != 0 {
		goto bC
	}
	dY = aJ
	dZ = 22
bD:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = dY
	av = dZ
	bh = fT
	bq = gH
	goto q
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bf) < 9 {
		goto bF
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d1 != bf {
		b6 = d1
		goto bG
	}
	Fn2935(m, b+8)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = fU
bG:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fV+b6<<2))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6 + 1
bH:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b8) < uint32(d4) {
		dQ = b8
		as = d4
		b3 = dW
		at = aK
		goto bs
	}
	goto by
bC:
	dV = -1
	fQ = b3 + dV
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fQ)
	Fn2922(m, b+112, l1, aK)
	a = m.M
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dW = fR + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dX == dV {
		goto bE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dY = fS
	dZ = dX
	goto bD
bF:
	if bf != 8 {
		d2 = bf
		b7 = b + 44
		d3 = dP
		goto bI
	}
	Fn2935(m, b+8)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d2 = fW
	b7 = dP
	d3 = fX
bI:
	*(*int32)(unsafe.Add(a, uint32(d3+d2<<2))) = d0
	fY = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fY + 1
	goto bH
bj:
	Fn2936(m, b+112)
	a = m.M
	goto H
bk:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f8
	goto a
bJ:
	Fn659(m, b+112)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gV
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f7
	goto a
bl:
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = f6
	gT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(bi))) = 2
	m.G0 = o + 32
	goto bJ
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	goto a
ai:
	if uint32(P) < 2 {
		goto bK
	}
	ca = m.Env.PyUnicode_New(m, P, int32(127))
	a = m.M
	if ca == 0 {
		goto bL
	}
	d8 = m.Env.PyUnicode_DATA(m, ca)
	a = m.M
	if P == 0 {
		goto bM
	}
	base.MemoryCopy(m, d8, bj, P)
bM:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(d8+P))) = uint8(ga)
	cb = ca
	goto m
bL:
	gc = m.G1
	Fn167(m, gc+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	d9 = m.Env.PyUnicode_FromStringAndSize(m, bj, P)
	a = m.M
	if d9 != 0 {
		cb = d9
		goto m
	}
	gb = m.G1
	Fn167(m, gb+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cc = N
	goto ad
l:
	aw = 6
	ax = cc
	goto e
ae:
	ea = 6
	goto af
ag:
	eb = aY
	goto ah
W:
	ch = ag
	goto X
s:
	aL = 6
	aM = ch
	goto g
Y:
	ed = 6
	goto Z
aa:
	ee = aW
	goto ab
Q:
	ck = ae
	goto R
r:
	aN = 6
	aO = ck
	goto f
S:
	eg = 6
	goto T
U:
	eh = aT
	goto V
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, ev, b, cq, ew, aS, aT, ad, aU, ay, ae, ex, aV, aW, af, aX int32
	var az, ag, ey, aA, aY, ah, aB, aC, N, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, cr, cs, ct, cu, eJ, eK, br, aZ, cv, eL, an, bs, cw int32
	var cx, bt, eM, ai, eN, cy, eO, bu, eP, eQ, eR, cz, eS, aj, cA, eT int32
	var eU, cB, eV, bv, bw, j, eW, ao, cC, bx, cD, q, eX, k, cE, a0 int32
	var eY, a1, eZ, ap, e0, cF, by, cG, cH, aD, cI, a2, cJ, e1, e2, cK int32
	var a3, cL, bz, e3, bA, cM, cN, bB, cO, e4, e5, e6, e7, cP, cQ, e8 int32
	var bC, l, e9, z, bD, aq, cR, ar, cS, bE, O, cT, bF, fa, fb, cU int32
	var bG, bH, cV, cW, a4, cX, a5, cY, fc, fd, a6, bI, fe, bJ, cZ, c0 int32
	var bK, c1, ff, fg, fh, fi, c2, c3, fj, bL, c4, fk, fl, fm, c5, fn int32
	var fo, c6, fp, fq, fr, c7, fs, ft, fu, fv, c8, fw, fx, c9, da, fy int32
	var fz, db, a7, a8, a9, ba, bb, dc, dd, aE, aF, aG, aH, aI, de, df int32
	var bM, dg, bN, dh, bO, bP, di, bQ, dj, dk, bR, dl, dm, dn, fA, fB int32
	var do, dp, fC, bc, bS, dq, dr, ds, r, n, s, t, u, bT, dt, bU int32
	var bV, bW, du, dv, bX, dw, dx, bY, dy, dz, dA, fD, fE, dB, dC, fF int32
	var fG, dD, dE, fH, dF, dG, dH, fI, fJ, dI, bZ, dJ, fK, A, bd, dK int32
	var fL, b0, fM, dL, fN, fO, b1, dM, dN, fP, b2, dO, dP, dQ, as, b3 int32
	var at, dR, au, dS, b4, be, dT, aJ, aK, dU, b5, dV, fQ, fR, dW, dX int32
	var fS, dY, dZ, fT, d0, bf, d1, fU, b6, fV, fW, fX, d2, b7, d3, fY int32
	var b8, d4, ak, al, am, bg, av, bh, fZ, f0, f1, bi, f2, d5, f3, o int32
	var f4, f5, b9, f6, f7, f8, P, d6, bj, d7, f9, ca, d8, ga, d9, gb int32
	var gc, cb, cc, cd, gd, ce, ge, cf, gf, cg, gg, ea, eb, aw, ax, ch int32
	var ec, gh, ci, gi, cj, gj, ed, ee, aL, aM, ck, ef, gk, cl, gl, cm int32
	var gm, eg, eh, aN, aO int32
	var ei, gn, gp, aP, aQ, c, d, e, f, g, h, i, B, Q, C, bk int64
	var ej, D, R, ek, E, S, v, F, bl, T, bm, el, G, U, em, H int64
	var V, w, W, I, X, J, Y, x, Z, K, aa, L, ab, p, ac, gq int64
	var gr, gs, gt, gu, gv, gw, gx, bn, en, eo, gy, gz, gA, gB, aR, ep int64
	var eq, gC, cn, gD, er, es, bo, co, gE, cp, gF, et, eu, bp, gG, gH int64
	var bq, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	_, _, _, _, _, _ = ex, ey, ez, gg, gj, gm
	y = 0
	ei = 0
	ev = m.G0
	b = ev - 176
	m.G0 = b
	cq = l2 & 255
	switch cq + -91 {
	case 0:
		goto J
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto K
	case 11:
		goto L
	case 19:
		goto M
	case 25:
		goto N
	case 32:
		goto O
	default:
	}
	if cq == 34 {
		goto P
	}
K:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2939(m, l0, l1+12, l2, ew)
	a = m.M
a:
	m.G0 = b + 176
	return
i:
	if uint32(ad) < uint32(ae) {
		goto Q
	}
	ck = ad
R:
	if uint32(ae) <= uint32(ad) {
		goto r
	}
	ef = 10
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ad))))
	if gk != 117 {
		aN = ef
		aO = ad
		goto f
	}
	cl = aS + 2
	if uint32(ae) <= uint32(cl) {
		goto r
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aU+cl))))
	if gl != 108 {
		aN = ef
		aO = cl
		goto f
	}
	if uint32(ae) <= uint32(ay) {
		aN = 6
		aO = ck
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ay))))
	gm = base.B2i32(cm == 108)
	if cm == 108 {
		goto S
	}
	eg = 10
T:
	if cm == 108 {
		goto U
	}
	eh = ay
V:
	aN = eg
	aO = eh
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
j:
	if uint32(af) < uint32(ag) {
		goto W
	}
	ch = af
X:
	if uint32(ag) <= uint32(af) {
		goto s
	}
	ec = 10
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aX+af))))
	if gh != 114 {
		aL = ec
		aM = af
		goto g
	}
	ci = aV + 2
	if uint32(ag) <= uint32(ci) {
		goto s
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ci))))
	if gi != 117 {
		aL = ec
		aM = ci
		goto g
	}
	if uint32(ag) <= uint32(az) {
		aL = 6
		aM = ch
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aX+az))))
	gj = base.B2i32(cj == 101)
	if cj == 101 {
		goto Y
	}
	ed = 10
Z:
	if cj == 101 {
		goto aa
	}
	ee = az
ab:
	aL = ed
	aM = ee
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	goto a
k:
	if uint32(ah) < uint32(N) {
		goto ac
	}
	cc = ah
ad:
	if uint32(N) <= uint32(ah) {
		goto l
	}
	cd = 10
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ah))))
	if gd != 97 {
		aw = cd
		ax = ah
		goto e
	}
	ce = aA + 2
	if uint32(N) <= uint32(ce) {
		goto l
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ce))))
	if ge != 108 {
		aw = cd
		ax = ce
		goto e
	}
	cf = aA + 3
	if uint32(N) <= uint32(cf) {
		goto l
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cf))))
	if gf != 115 {
		aw = cd
		ax = cf
		goto e
	}
	if uint32(N) <= uint32(aC) {
		aw = 6
		ax = cc
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aC))))
	gg = base.B2i32(cg == 101)
	if cg == 101 {
		goto ae
	}
	ea = 10
af:
	if cg == 101 {
		goto ag
	}
	eb = aC
ah:
	aw = ea
	ax = eb
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	goto a
t:
	if d6&1 != 0 {
		goto ai
	}
	d7 = m.Env.PyUnicode_FromStringAndSize(m, bj, P)
	a = m.M
	if d7 != 0 {
		cb = d7
		goto m
	}
	f9 = m.G1
	Fn167(m, f9+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if bs != 93 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	fH = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fH
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	goto a
b:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bT == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dt == 0 {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gE = *(*int64)(unsafe.Add(a, uint32(bU)))
	bV = bU
	bW = bU + 8
	du = dt
	cp = (gE ^ -1) & -9187201950435737472
al:
	if cp != 0 {
		bY = bV
		dy = bW
		bp = cp
		goto am
	}
	dv = bV
	bX = bW
an:
	dw = bX + 8
	dx = dv + -96
	gF = *(*int64)(unsafe.Add(a, uint32(bX)))
	et = -9187201950435737472
	eu = gF & et
	if eu == et {
		dv = dx
		bX = dw
		goto an
	}
	bY = dx
	dy = dw
	bp = eu ^ -9187201950435737472
am:
	dz = 0
	dA = bY + (dz-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3))*12
	fD = *(*int32)(unsafe.Add(a, uint32(dA+-12)))
	if fD == dz {
		goto ao
	}
	fE = *(*int32)(unsafe.Add(a, uint32(dA+-8)))
	m.Env.Free(m, fE)
	a = m.M
ao:
	dB = du + -1
	if dB != 0 {
		bV = bY
		bW = dy
		du = dB
		cp = (bp + -1) & bp
		goto al
	}
ak:
	dC = bT * 12 & -8
	if dC+bT == -25 {
		goto v
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fF-dC+-16)
	a = m.M
v:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fG == 0 {
		goto w
	}
	if 9 < uint32(n) {
		goto w
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
x:
	r = dq
	n = dr
	s = ds
	t = base.I32_wrap_i64(int64(uint64(co) >> 32))
	u = base.I32_wrap_i64(co)
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bc
	dq = bc
	dr = bS
	co = p
	ds = y
	goto x
ap:
	bc = ao
	bS = 17
	goto n
o:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dg == 0 {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gC = *(*int64)(unsafe.Add(a, uint32(bN)))
	dh = dg
	bO = bN
	bP = bN + 8
	cn = (gC ^ -1) & -9187201950435737472
ar:
	if cn != 0 {
		bR = bO
		dl = bP
		bo = cn
		goto as
	}
	di = bO
	bQ = bP
at:
	dj = bQ + 8
	dk = di + -96
	gD = *(*int64)(unsafe.Add(a, uint32(bQ)))
	er = -9187201950435737472
	es = gD & er
	if es == er {
		di = dk
		bQ = dj
		goto at
	}
	bR = dk
	dl = dj
	bo = es ^ -9187201950435737472
as:
	dm = 0
	dn = bR + (dm-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3))*12
	fA = *(*int32)(unsafe.Add(a, uint32(dn+-12)))
	if fA == dm {
		goto au
	}
	fB = *(*int32)(unsafe.Add(a, uint32(dn+-8)))
	m.Env.Free(m, fB)
	a = m.M
au:
	do = dh + -1
	if do != 0 {
		dh = do
		bO = bR
		bP = dl
		cn = (bo + -1) & bo
		goto ar
	}
aq:
	dp = bM * 12 & -8
	if dp+bM == -25 {
		goto h
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fC-dp+-16)
	a = m.M
	goto h
y:
	if cC != 125 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao + 1
	goto o
p:
	de = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < de {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = df
	if df != 0 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	r = aE
	n = aF
	s = aG
	t = aH
	u = aI
	goto b
z:
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dc {
		r = a7
		n = a8
		s = a9
		t = ba
		u = bb
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dd
	if dd != 0 {
		r = a7
		n = a8
		s = a9
		t = ba
		u = bb
		goto b
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	r = a7
	n = a8
	s = a9
	t = ba
	u = bb
	goto b
A:
	a7 = db
	a8 = 6
	a9 = a4
	ba = y
	bb = y
	goto z
av:
	fz = m.G1
	Fn167(m, fz+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fy = m.G1
	Fn167(m, fy+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	c9 = 0
	da = m.Env.PyList_New(m, c9)
	a = m.M
	if da == c9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = da
	goto a
ay:
	fu = *(*int32)(unsafe.Add(a, uint32(aB+ah)))
	if fu != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aY
	fv = m.G31
	c8 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < c8 {
		goto az
	}
	fw = m.G31
	*(*int32)(unsafe.Add(a, uint32(fw))) = c8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fx = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fx
	goto a
aA:
	c6 = aX + af
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c6+2))))
	if fp|fq<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aW
	fr = m.G19
	c7 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < c7 {
		goto aB
	}
	fs = m.G19
	*(*int32)(unsafe.Add(a, uint32(fs))) = c7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ft = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ft
	goto a
aC:
	c4 = aU + ad
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c4+2))))
	if fk|fl<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT
	fm = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < c5 {
		goto aD
	}
	fn = m.G15
	*(*int32)(unsafe.Add(a, uint32(fn))) = c5 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fo = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fo
	goto a
O:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		goto aw
	}
	eN = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[0])))
	if cy != 0 {
		bu = cy
		goto aE
	}
	eO = Fn267(m)
	a = m.M
	bu = eO
aE:
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bu)))
	cz = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	if cz != 0 {
		aj = cz
		goto aF
	}
	eS = Fn268(m)
	a = m.M
	aj = eS
aF:
	cA = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	eU = m.T0[eT].(func(*base.Module, int32) int32)(m, eR)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gp
	aP = *(*int64)(unsafe.Add(a, uint32(aj+8)))
	aQ = aP ^ base.I64_extend_i32_u(eU)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	B = -6364136223846793006
	Q = (aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))) * B
	C = 3278503208170049880
	bk = Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64)))) ^ aQ*C
	ej = *(*int64)(unsafe.Add(a, uint32(aj)+56))
	D = bk ^ ej
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * B
	ek = *(*int64)(unsafe.Add(a, uint32(aj)+32))
	E = D*C ^ (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) ^ ek
	S = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * B
	v = S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64)))) ^ E*C
	F = *(*int64)(unsafe.Add(a, uint32(aj)))
	bl = F ^ -1
	T = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bl
	bm = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(T<<(uint(c)%64)|T&d<<(uint(e)%64)|(T&f<<(uint(g)%64)|T&h<<(uint(i)%64))|(int64(uint64(T)>>(uint(i)%64))&h|int64(uint64(T)>>(uint(g)%64))&f|(int64(uint64(T)>>(uint(e)%64))&d|int64(uint64(T)>>(uint(c)%64))))^v*bm, v)
	el = *(*int64)(unsafe.Add(a, uint32(aj)+48))
	G = bk ^ el
	U = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * B
	em = *(*int64)(unsafe.Add(a, uint32(aj)+40))
	H = G*C ^ (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))) ^ em
	V = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * B
	w = V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64)))) ^ H*C
	W = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(W<<(uint(c)%64)|W&d<<(uint(e)%64)|(W&f<<(uint(g)%64)|W&h<<(uint(i)%64))|(int64(uint64(W)>>(uint(i)%64))&h|int64(uint64(W)>>(uint(g)%64))&f|(int64(uint64(W)>>(uint(e)%64))&d|int64(uint64(W)>>(uint(c)%64))))^w*bm, w)
	I = bk ^ em
	X = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * B
	J = ej ^ (I*C ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))))
	Y = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * B
	x = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ J*C
	Z = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^x*bm, x)
	K = bk ^ ek
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * B
	L = el ^ (K*C ^ (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))))
	ab = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * B
	p = ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64)))) ^ L*C
	ac = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ac<<(uint(c)%64)|ac&d<<(uint(e)%64)|(ac&f<<(uint(g)%64)|ac&h<<(uint(i)%64))|(int64(uint64(ac)>>(uint(i)%64))&h|int64(uint64(ac)>>(uint(g)%64))&f|(int64(uint64(ac)>>(uint(e)%64))&d|int64(uint64(ac)>>(uint(c)%64))))^p*bm, p)
	cB = 4
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = eV + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bw) <= uint32(bv) {
		bc = bv
		bS = cB
		goto n
	}
	j = l1 + 12
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = bv
aG:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eW+ao))))
	bx = cC + -9
	if 25 < uint32(bx) {
		goto y
	}
	if int32(1)<<(uint(bx)%32)&8388627 != 0 {
		goto aH
	}
	if bx != 25 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao
	cD = 48
	q = b + cD
	eX = m.G0
	k = eX - cD
	m.G0 = k
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cE, a0, eY, l1, 0)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gr
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if eZ != 1 {
		goto aI
	}
	gs = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gt
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a1
B:
	m.G0 = k + 48
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cI != -1 {
		dq = cH
		dr = cI
		co = bn
		ds = aD
		goto x
	}
	if aD == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bn
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(bn), base.I32_wrap_i64(int64(uint64(bn)>>32)), a2)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ == -1 {
		goto aJ
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = e1
	n = cJ
	s = e2
	t = base.I32_wrap_i64(int64(uint64(en) >> 32))
	u = base.I32_wrap_i64(en)
	goto b
J:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	br = eK + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aZ) <= uint32(br) {
		bt = br
		goto aK
	}
	cv = b + 100
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = br
aL:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(eL+an))))
	cw = bs + -9
	if 23 < uint32(cw) {
		goto u
	}
	if int32(1)<<(uint(cw)%32)&8388627 == 0 {
		goto u
	}
	cx = an + 1
	if aZ != cx {
		an = cx
		goto aL
	}
	bt = aZ
aK:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bt
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eM != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
P:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+112, eA, eB, eC, l1, base.B2i32(eD == 2))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE != 0 {
		goto aM
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eI
	P = eG
	d6 = eF
	bj = eH
	goto t
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = aA + 5
	ah = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = aA + 4
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ez = base.B2i32(uint32(N) <= uint32(aC))
	if uint32(N) <= uint32(aC) {
		goto k
	}
	if uint32(ah) <= uint32(aY) {
		goto ay
	}
	goto k
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = aV + 4
	af = aV + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = aV + 3
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ey = base.B2i32(uint32(ag) <= uint32(az))
	if uint32(ag) <= uint32(az) {
		goto j
	}
	if uint32(af) <= uint32(aW) {
		goto aA
	}
	goto j
M:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = aS + 4
	ad = aS + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aS + 3
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ex = base.B2i32(uint32(ae) <= uint32(ay))
	if uint32(ae) <= uint32(ay) {
		goto i
	}
	if uint32(ad) <= uint32(aT) {
		goto aC
	}
	goto i
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == -1 {
		P = cs
		d6 = cr
		bj = ct
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	goto a
aJ:
	a3 = Fn2953(m, b+160)
	a = m.M
	cL = 6
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(a2) < uint32(bz) {
		goto aN
	}
	aE = a2
	aF = cL
	aG = aD
	aH = y
	aI = y
	goto p
aO:
	bc = bw
	bS = cB
	goto n
aH:
	cK = ao + 1
	if bw != cK {
		ao = cK
		goto aG
	}
	goto aO
aI:
	gu = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gv
	if uint32(a0) <= uint32(a1) {
		by = a1
		goto C
	}
	ap = a1
aP:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cE+ap))))
	switch e0 + -9 {
	case 0, 1, 4, 23:
		goto aQ
	default:
	case 49:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cG = ap
aS:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cG
	goto B
aR:
	gw = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cG = by
	goto aS
aT:
	by = a0
	goto C
aQ:
	cF = ap + 1
	if a0 != cF {
		ap = cF
		goto aP
	}
	goto aT
aN:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = a2
aU:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e3+bA))))
	cN = cM + -9
	if 23 < uint32(cN) {
		goto aV
	}
	if int32(1)<<(uint(cN)%32)&8388627 != 0 {
		goto aW
	}
aV:
	bB = b + 48
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cO == 0 {
		goto aX
	}
	e4 = cO + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e4)
	Fn2923(m, bB, l1, cM)
	a = m.M
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e6 = e5 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e6)
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cQ != -1 {
		eo = *(*int64)(unsafe.Add(a, uint32(b)+56))
		e8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aE = e8
		aF = cQ
		aG = cP
		aH = base.I32_wrap_i64(int64(uint64(eo) >> 32))
		aI = base.I32_wrap_i64(eo)
		goto p
	}
	Fn2931(m, ai, a3, cP)
	a = m.M
aZ:
	l = b + 48
	e9 = m.G0
	z = e9 - 32
	m.G0 = z
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aq) <= uint32(bD) {
		cV = bD
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = bD
a0:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+ar))))
	switch cS + -9 {
	case 0, 1, 4, 23:
		goto a1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a2
	case 35:
		goto a3
	default:
	}
	if cS == 125 {
		goto a4
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = z + 32
	cW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cX == -1 {
		goto a5
	}
	r = cW
	n = cX
	s = a4
	t = base.I32_wrap_i64(int64(uint64(aR) >> 32))
	u = base.I32_wrap_i64(aR)
	goto b
a6:
	aE = bz
	aF = cL
	aG = aD
	aH = y
	aI = y
	goto p
aW:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aU
	}
	goto a6
aX:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = e7
	goto aY
E:
	if cT == 125 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a8:
	cV = aq
	goto D
a1:
	bH = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if aq != bH {
		ar = bH
		goto a0
	}
	goto a8
a4:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar + 1
	goto c
a3:
	bE = ar + 1
	if uint32(aq) <= uint32(bE) {
		bG = bE
		goto F
	}
	O = bE
a9:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cR+O))))
	bF = cT + -9
	if 25 < uint32(bF) {
		goto E
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto ba
	}
	if bF != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	Fn2928(m, z+12, j, l1)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if fa != -1 {
		fb = *(*int32)(unsafe.Add(a, uint32(z)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = fb
		gy = *(*int64)(unsafe.Add(a, uint32(z)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gy
		gz = *(*int64)(unsafe.Add(a, uint32(z)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gz
		goto c
	}
	gA = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
bb:
	bG = aq
	goto F
ba:
	cU = O + 1
	if uint32(cU) < uint32(aq) {
		O = cU
		goto a9
	}
	goto bb
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	goto c
a5:
	if a4 == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aR
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(aR), base.I32_wrap_i64(int64(uint64(aR)>>32)), a5)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cY != -1 {
		ep = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fc = *(*int32)(unsafe.Add(a, uint32(b)+64))
		fd = *(*int32)(unsafe.Add(a, uint32(b)+52))
		r = fc
		n = cY
		s = fd
		t = base.I32_wrap_i64(int64(uint64(ep) >> 32))
		u = base.I32_wrap_i64(ep)
		goto b
	}
	a6 = Fn2953(m, b+8)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a5) < uint32(bI)) {
		db = a5
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = a5
bc:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(fe+bJ))))
	c0 = cZ + -9
	if 23 < uint32(c0) {
		goto bd
	}
	if int32(1)<<(uint(c0)%32)&8388627 != 0 {
		goto be
	}
bd:
	bK = b + 48
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if c1 == 0 {
		goto bf
	}
	ff = c1 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(ff)
	Fn2923(m, bK, l1, cZ)
	a = m.M
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fh = fg + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fh)
bg:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c3 != -1 {
		eq = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fj = *(*int32)(unsafe.Add(a, uint32(b)+64))
		a7 = fj
		a8 = c3
		a9 = c2
		ba = base.I32_wrap_i64(int64(uint64(eq) >> 32))
		bb = base.I32_wrap_i64(eq)
		goto z
	}
	Fn2931(m, ai, a6, c2)
	a = m.M
	goto aZ
bh:
	db = bI
	goto A
be:
	bL = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bL
	if bI != bL {
		bJ = bL
		goto bc
	}
	goto bh
bf:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 22
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = fi
	goto bg
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dG != 0 {
		goto bi
	}
	bg = an
	av = 22
	bh = aZ
	bq = ei
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fZ == 0 {
		goto G
	}
	if 9 < uint32(av) {
		goto G
	}
	if int32(1)<<(uint(av)%32)&888 != 0 {
		goto bj
	}
G:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f0
	gI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gJ
	Fn284(m, b+8)
	a = m.M
	goto a
H:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gO
	Fn2937(m, b+48, b+112)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f1 == 0 {
		goto bk
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gS
	bi = b + 92
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d5 = 0
	f3 = m.G0
	o = f3 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d5
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f4 + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	f5 = Fn438(m, b+112, o+12)
	a = m.M
	if f5 == d5 {
		goto bl
	}
	b9 = m.G1
	Fn223(m, b9+461977, 55, o+31, b9+524500, b9+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dH = -1
	fI = dG + dH
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fI)
	Fn2923(m, b+112, l1, bs)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dI = fJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dI)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dJ != dH {
		fK = *(*int32)(unsafe.Add(a, uint32(b)+128))
		gG = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bg = fK
		av = dJ
		bh = bZ
		bq = gG
		goto q
	}
	A = b + 8
	bd = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if uint32(bd) < 9 {
		goto bm
	}
	dK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dK != bd {
		b0 = dK
		goto bn
	}
	Fn2935(m, A)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = fL
bn:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b0 + 1
	fM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(fM+b0<<2))) = bZ
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b2) < uint32(dO) {
		goto bp
	}
	ak = b2
	al = 3
	am = y
d:
	bg = ak
	av = al
	bh = am&255<<8 | 1
	bq = ei
	goto q
bm:
	dL = b + 12
	if bd == 8 {
		goto bq
	}
	b1 = b + 44
	dM = bd
	dN = dL
br:
	*(*int32)(unsafe.Add(a, uint32(dN+dM<<2))) = bZ
	fP = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = fP + 1
	goto bo
bq:
	Fn2935(m, A)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b1 = dL
	dM = fN
	dN = fO
	goto br
bp:
	dP = b + 12
	dQ = b2
	as = dO
	b3 = dI
	at = y
bs:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = dQ
bt:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+au))))
	switch dS + -9 {
	case 0, 1, 4, 23:
		goto bu
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bv
	case 35:
		goto bw
	default:
	}
	if dS == 93 {
		goto bx
	}
bv:
	ak = au
	al = 8
	am = at
	goto d
by:
	ak = b8
	al = 3
	am = aK
	goto d
I:
	if aK != 93 {
		goto bz
	}
	ak = aJ
	al = 19
	am = at
	goto d
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au + 1
	goto H
bw:
	be = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	dT = 6
	if uint32(as) <= uint32(be) {
		ak = be
		al = dT
		am = at
		goto d
	}
	aJ = be
bA:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dR+aJ))))
	dU = aK + -9
	if 23 < uint32(dU) {
		goto I
	}
	if int32(1)<<(uint(dU)%32)&8388627 == 0 {
		goto I
	}
	b5 = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if as != b5 {
		aJ = b5
		goto bA
	}
	ak = as
	al = dT
	am = at
	goto d
bB:
	ak = as
	al = 3
	am = at
	goto d
bu:
	b4 = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b4
	if as != b4 {
		au = b4
		goto bt
	}
	goto bB
bz:
	if b3&255 != 0 {
		goto bC
	}
	dY = aJ
	dZ = 22
bD:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = dY
	av = dZ
	bh = fT
	bq = gH
	goto q
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bf) < 9 {
		goto bF
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d1 != bf {
		b6 = d1
		goto bG
	}
	Fn2935(m, b+8)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = fU
bG:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fV+b6<<2))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6 + 1
bH:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b8) < uint32(d4) {
		dQ = b8
		as = d4
		b3 = dW
		at = aK
		goto bs
	}
	goto by
bC:
	dV = -1
	fQ = b3 + dV
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fQ)
	Fn2923(m, b+112, l1, aK)
	a = m.M
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dW = fR + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dX == dV {
		goto bE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dY = fS
	dZ = dX
	goto bD
bF:
	if bf != 8 {
		d2 = bf
		b7 = b + 44
		d3 = dP
		goto bI
	}
	Fn2935(m, b+8)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d2 = fW
	b7 = dP
	d3 = fX
bI:
	*(*int32)(unsafe.Add(a, uint32(d3+d2<<2))) = d0
	fY = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fY + 1
	goto bH
bj:
	Fn2936(m, b+112)
	a = m.M
	goto H
bk:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f8
	goto a
bJ:
	Fn659(m, b+112)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gV
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f7
	goto a
bl:
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = f6
	gT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(bi))) = 2
	m.G0 = o + 32
	goto bJ
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	goto a
ai:
	if uint32(P) < 2 {
		goto bK
	}
	ca = m.Env.PyUnicode_New(m, P, int32(127))
	a = m.M
	if ca == 0 {
		goto bL
	}
	d8 = m.Env.PyUnicode_DATA(m, ca)
	a = m.M
	if P == 0 {
		goto bM
	}
	base.MemoryCopy(m, d8, bj, P)
bM:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(d8+P))) = uint8(ga)
	cb = ca
	goto m
bL:
	gc = m.G1
	Fn167(m, gc+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	d9 = m.Env.PyUnicode_FromStringAndSize(m, bj, P)
	a = m.M
	if d9 != 0 {
		cb = d9
		goto m
	}
	gb = m.G1
	Fn167(m, gb+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cc = N
	goto ad
l:
	aw = 6
	ax = cc
	goto e
ae:
	ea = 6
	goto af
ag:
	eb = aY
	goto ah
W:
	ch = ag
	goto X
s:
	aL = 6
	aM = ch
	goto g
Y:
	ed = 6
	goto Z
aa:
	ee = aW
	goto ab
Q:
	ck = ae
	goto R
r:
	aN = 6
	aO = ck
	goto f
S:
	eg = 6
	goto T
U:
	eh = aT
	goto V
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, ev, b, cq, ew, aS, aT, ad, aU, ay, ae, ex, aV, aW, af, aX int32
	var az, ag, ey, aA, aY, ah, aB, aC, N, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, cr, cs, ct, cu, eJ, eK, br, aZ, cv, eL, an, bs, cw int32
	var cx, bt, eM, ai, eN, cy, eO, bu, eP, eQ, eR, cz, eS, aj, cA, eT int32
	var eU, cB, eV, bv, bw, j, eW, ao, cC, bx, cD, q, eX, k, cE, a0 int32
	var eY, a1, eZ, ap, e0, cF, by, cG, cH, aD, cI, a2, cJ, e1, e2, cK int32
	var a3, cL, bz, e3, bA, cM, cN, bB, cO, e4, e5, e6, e7, cP, cQ, e8 int32
	var bC, l, e9, z, bD, aq, cR, ar, cS, bE, O, cT, bF, fa, fb, cU int32
	var bG, bH, cV, cW, a4, cX, a5, cY, fc, fd, a6, bI, fe, bJ, cZ, c0 int32
	var bK, c1, ff, fg, fh, fi, c2, c3, fj, bL, c4, fk, fl, fm, c5, fn int32
	var fo, c6, fp, fq, fr, c7, fs, ft, fu, fv, c8, fw, fx, c9, da, fy int32
	var fz, db, a7, a8, a9, ba, bb, dc, dd, aE, aF, aG, aH, aI, de, df int32
	var bM, dg, bN, dh, bO, bP, di, bQ, dj, dk, bR, dl, dm, dn, fA, fB int32
	var do, dp, fC, bc, bS, dq, dr, ds, r, n, s, t, u, bT, dt, bU int32
	var bV, bW, du, dv, bX, dw, dx, bY, dy, dz, dA, fD, fE, dB, dC, fF int32
	var fG, dD, dE, fH, dF, dG, dH, fI, fJ, dI, bZ, dJ, fK, A, bd, dK int32
	var fL, b0, fM, dL, fN, fO, b1, dM, dN, fP, b2, dO, dP, dQ, as, b3 int32
	var at, dR, au, dS, b4, be, dT, aJ, aK, dU, b5, dV, fQ, fR, dW, dX int32
	var fS, dY, dZ, fT, d0, bf, d1, fU, b6, fV, fW, fX, d2, b7, d3, fY int32
	var b8, d4, ak, al, am, bg, av, bh, fZ, f0, f1, bi, f2, d5, f3, o int32
	var f4, f5, b9, f6, f7, f8, P, d6, bj, d7, f9, ca, d8, ga, d9, gb int32
	var gc, cb, cc, cd, gd, ce, ge, cf, gf, cg, gg, ea, eb, aw, ax, ch int32
	var ec, gh, ci, gi, cj, gj, ed, ee, aL, aM, ck, ef, gk, cl, gl, cm int32
	var gm, eg, eh, aN, aO int32
	var ei, gn, gp, aP, aQ, c, d, e, f, g, h, i, B, Q, C, bk int64
	var ej, D, R, ek, E, S, v, F, bl, T, bm, el, G, U, em, H int64
	var V, w, W, I, X, J, Y, x, Z, K, aa, L, ab, p, ac, gq int64
	var gr, gs, gt, gu, gv, gw, gx, bn, en, eo, gy, gz, gA, gB, aR, ep int64
	var eq, gC, cn, gD, er, es, bo, co, gE, cp, gF, et, eu, bp, gG, gH int64
	var bq, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	_, _, _, _, _, _ = ex, ey, ez, gg, gj, gm
	y = 0
	ei = 0
	ev = m.G0
	b = ev - 176
	m.G0 = b
	cq = l2 & 255
	switch cq + -91 {
	case 0:
		goto J
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto K
	case 11:
		goto L
	case 19:
		goto M
	case 25:
		goto N
	case 32:
		goto O
	default:
	}
	if cq == 34 {
		goto P
	}
K:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2941(m, l0, l1+12, l2, ew)
	a = m.M
a:
	m.G0 = b + 176
	return
i:
	if uint32(ad) < uint32(ae) {
		goto Q
	}
	ck = ad
R:
	if uint32(ae) <= uint32(ad) {
		goto r
	}
	ef = 10
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ad))))
	if gk != 117 {
		aN = ef
		aO = ad
		goto f
	}
	cl = aS + 2
	if uint32(ae) <= uint32(cl) {
		goto r
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aU+cl))))
	if gl != 108 {
		aN = ef
		aO = cl
		goto f
	}
	if uint32(ae) <= uint32(ay) {
		aN = 6
		aO = ck
		goto f
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aU+ay))))
	gm = base.B2i32(cm == 108)
	if cm == 108 {
		goto S
	}
	eg = 10
T:
	if cm == 108 {
		goto U
	}
	eh = ay
V:
	aN = eg
	aO = eh
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
j:
	if uint32(af) < uint32(ag) {
		goto W
	}
	ch = af
X:
	if uint32(ag) <= uint32(af) {
		goto s
	}
	ec = 10
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aX+af))))
	if gh != 114 {
		aL = ec
		aM = af
		goto g
	}
	ci = aV + 2
	if uint32(ag) <= uint32(ci) {
		goto s
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ci))))
	if gi != 117 {
		aL = ec
		aM = ci
		goto g
	}
	if uint32(ag) <= uint32(az) {
		aL = 6
		aM = ch
		goto g
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aX+az))))
	gj = base.B2i32(cj == 101)
	if cj == 101 {
		goto Y
	}
	ed = 10
Z:
	if cj == 101 {
		goto aa
	}
	ee = az
ab:
	aL = ed
	aM = ee
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	goto a
k:
	if uint32(ah) < uint32(N) {
		goto ac
	}
	cc = ah
ad:
	if uint32(N) <= uint32(ah) {
		goto l
	}
	cd = 10
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ah))))
	if gd != 97 {
		aw = cd
		ax = ah
		goto e
	}
	ce = aA + 2
	if uint32(N) <= uint32(ce) {
		goto l
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ce))))
	if ge != 108 {
		aw = cd
		ax = ce
		goto e
	}
	cf = aA + 3
	if uint32(N) <= uint32(cf) {
		goto l
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aB+cf))))
	if gf != 115 {
		aw = cd
		ax = cf
		goto e
	}
	if uint32(N) <= uint32(aC) {
		aw = 6
		ax = cc
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+aC))))
	gg = base.B2i32(cg == 101)
	if cg == 101 {
		goto ae
	}
	ea = 10
af:
	if cg == 101 {
		goto ag
	}
	eb = aC
ah:
	aw = ea
	ax = eb
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	goto a
t:
	if d6&1 != 0 {
		goto ai
	}
	d7 = m.Env.PyUnicode_FromStringAndSize(m, bj, P)
	a = m.M
	if d7 != 0 {
		cb = d7
		goto m
	}
	f9 = m.G1
	Fn167(m, f9+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if bs != 93 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an + 1
	fH = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fH
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	goto a
b:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bT == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dt == 0 {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gE = *(*int64)(unsafe.Add(a, uint32(bU)))
	bV = bU
	bW = bU + 8
	du = dt
	cp = (gE ^ -1) & -9187201950435737472
al:
	if cp != 0 {
		bY = bV
		dy = bW
		bp = cp
		goto am
	}
	dv = bV
	bX = bW
an:
	dw = bX + 8
	dx = dv + -96
	gF = *(*int64)(unsafe.Add(a, uint32(bX)))
	et = -9187201950435737472
	eu = gF & et
	if eu == et {
		dv = dx
		bX = dw
		goto an
	}
	bY = dx
	dy = dw
	bp = eu ^ -9187201950435737472
am:
	dz = 0
	dA = bY + (dz-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3))*12
	fD = *(*int32)(unsafe.Add(a, uint32(dA+-12)))
	if fD == dz {
		goto ao
	}
	fE = *(*int32)(unsafe.Add(a, uint32(dA+-8)))
	m.Env.Free(m, fE)
	a = m.M
ao:
	dB = du + -1
	if dB != 0 {
		bV = bY
		bW = dy
		du = dB
		cp = (bp + -1) & bp
		goto al
	}
ak:
	dC = bT * 12 & -8
	if dC+bT == -25 {
		goto v
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fF-dC+-16)
	a = m.M
v:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fG == 0 {
		goto w
	}
	if 9 < uint32(n) {
		goto w
	}
	if int32(1)<<(uint(n)%32)&888 != 0 {
		goto h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
x:
	r = dq
	n = dr
	s = ds
	t = base.I32_wrap_i64(int64(uint64(co) >> 32))
	u = base.I32_wrap_i64(co)
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bc
	dq = bc
	dr = bS
	co = p
	ds = y
	goto x
ap:
	bc = ao
	bS = 17
	goto n
o:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dg == 0 {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gC = *(*int64)(unsafe.Add(a, uint32(bN)))
	dh = dg
	bO = bN
	bP = bN + 8
	cn = (gC ^ -1) & -9187201950435737472
ar:
	if cn != 0 {
		bR = bO
		dl = bP
		bo = cn
		goto as
	}
	di = bO
	bQ = bP
at:
	dj = bQ + 8
	dk = di + -96
	gD = *(*int64)(unsafe.Add(a, uint32(bQ)))
	er = -9187201950435737472
	es = gD & er
	if es == er {
		di = dk
		bQ = dj
		goto at
	}
	bR = dk
	dl = dj
	bo = es ^ -9187201950435737472
as:
	dm = 0
	dn = bR + (dm-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bo)))>>3))*12
	fA = *(*int32)(unsafe.Add(a, uint32(dn+-12)))
	if fA == dm {
		goto au
	}
	fB = *(*int32)(unsafe.Add(a, uint32(dn+-8)))
	m.Env.Free(m, fB)
	a = m.M
au:
	do = dh + -1
	if do != 0 {
		dh = do
		bO = bR
		bP = dl
		cn = (bo + -1) & bo
		goto ar
	}
aq:
	dp = bM * 12 & -8
	if dp+bM == -25 {
		goto h
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m.Env.Free(m, fC-dp+-16)
	a = m.M
	goto h
y:
	if cC != 125 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao + 1
	goto o
p:
	de = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < de {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = df
	if df != 0 {
		r = aE
		n = aF
		s = aG
		t = aH
		u = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	r = aE
	n = aF
	s = aG
	t = aH
	u = aI
	goto b
z:
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dc {
		r = a7
		n = a8
		s = a9
		t = ba
		u = bb
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dd
	if dd != 0 {
		r = a7
		n = a8
		s = a9
		t = ba
		u = bb
		goto b
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	r = a7
	n = a8
	s = a9
	t = ba
	u = bb
	goto b
A:
	a7 = db
	a8 = 6
	a9 = a4
	ba = y
	bb = y
	goto z
av:
	fz = m.G1
	Fn167(m, fz+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fy = m.G1
	Fn167(m, fy+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	c9 = 0
	da = m.Env.PyList_New(m, c9)
	a = m.M
	if da == c9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = da
	goto a
ay:
	fu = *(*int32)(unsafe.Add(a, uint32(aB+ah)))
	if fu != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aY
	fv = m.G31
	c8 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < c8 {
		goto az
	}
	fw = m.G31
	*(*int32)(unsafe.Add(a, uint32(fw))) = c8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fx = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fx
	goto a
aA:
	c6 = aX + af
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c6+2))))
	if fp|fq<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aW
	fr = m.G19
	c7 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < c7 {
		goto aB
	}
	fs = m.G19
	*(*int32)(unsafe.Add(a, uint32(fs))) = c7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ft = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ft
	goto a
aC:
	c4 = aU + ad
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c4+2))))
	if fk|fl<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT
	fm = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < c5 {
		goto aD
	}
	fn = m.G15
	*(*int32)(unsafe.Add(a, uint32(fn))) = c5 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	fo = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fo
	goto a
O:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		goto aw
	}
	eN = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[0])))
	if cy != 0 {
		bu = cy
		goto aE
	}
	eO = Fn267(m)
	a = m.M
	bu = eO
aE:
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bu)))
	cz = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	if cz != 0 {
		aj = cz
		goto aF
	}
	eS = Fn268(m)
	a = m.M
	aj = eS
aF:
	cA = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	eU = m.T0[eT].(func(*base.Module, int32) int32)(m, eR)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gp
	aP = *(*int64)(unsafe.Add(a, uint32(aj+8)))
	aQ = aP ^ base.I64_extend_i32_u(eU)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	B = -6364136223846793006
	Q = (aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))) * B
	C = 3278503208170049880
	bk = Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64)))) ^ aQ*C
	ej = *(*int64)(unsafe.Add(a, uint32(aj)+56))
	D = bk ^ ej
	R = (D<<(uint(c)%64) | D&d<<(uint(e)%64) | (D&f<<(uint(g)%64) | D&h<<(uint(i)%64)) | (int64(uint64(D)>>(uint(i)%64))&h | int64(uint64(D)>>(uint(g)%64))&f | (int64(uint64(D)>>(uint(e)%64))&d | int64(uint64(D)>>(uint(c)%64))))) * B
	ek = *(*int64)(unsafe.Add(a, uint32(aj)+32))
	E = D*C ^ (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) ^ ek
	S = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * B
	v = S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64)))) ^ E*C
	F = *(*int64)(unsafe.Add(a, uint32(aj)))
	bl = F ^ -1
	T = (v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))) * bl
	bm = F<<(uint(c)%64) | F&d<<(uint(e)%64) | (F&f<<(uint(g)%64) | F&h<<(uint(i)%64)) | (int64(uint64(F)>>(uint(i)%64))&h | int64(uint64(F)>>(uint(g)%64))&f | (int64(uint64(F)>>(uint(e)%64))&d | int64(uint64(F)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_rotl(T<<(uint(c)%64)|T&d<<(uint(e)%64)|(T&f<<(uint(g)%64)|T&h<<(uint(i)%64))|(int64(uint64(T)>>(uint(i)%64))&h|int64(uint64(T)>>(uint(g)%64))&f|(int64(uint64(T)>>(uint(e)%64))&d|int64(uint64(T)>>(uint(c)%64))))^v*bm, v)
	el = *(*int64)(unsafe.Add(a, uint32(aj)+48))
	G = bk ^ el
	U = (G<<(uint(c)%64) | G&d<<(uint(e)%64) | (G&f<<(uint(g)%64) | G&h<<(uint(i)%64)) | (int64(uint64(G)>>(uint(i)%64))&h | int64(uint64(G)>>(uint(g)%64))&f | (int64(uint64(G)>>(uint(e)%64))&d | int64(uint64(G)>>(uint(c)%64))))) * B
	em = *(*int64)(unsafe.Add(a, uint32(aj)+40))
	H = G*C ^ (U<<(uint(c)%64) | U&d<<(uint(e)%64) | (U&f<<(uint(g)%64) | U&h<<(uint(i)%64)) | (int64(uint64(U)>>(uint(i)%64))&h | int64(uint64(U)>>(uint(g)%64))&f | (int64(uint64(U)>>(uint(e)%64))&d | int64(uint64(U)>>(uint(c)%64))))) ^ em
	V = (H<<(uint(c)%64) | H&d<<(uint(e)%64) | (H&f<<(uint(g)%64) | H&h<<(uint(i)%64)) | (int64(uint64(H)>>(uint(i)%64))&h | int64(uint64(H)>>(uint(g)%64))&f | (int64(uint64(H)>>(uint(e)%64))&d | int64(uint64(H)>>(uint(c)%64))))) * B
	w = V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64)))) ^ H*C
	W = (w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_rotl(W<<(uint(c)%64)|W&d<<(uint(e)%64)|(W&f<<(uint(g)%64)|W&h<<(uint(i)%64))|(int64(uint64(W)>>(uint(i)%64))&h|int64(uint64(W)>>(uint(g)%64))&f|(int64(uint64(W)>>(uint(e)%64))&d|int64(uint64(W)>>(uint(c)%64))))^w*bm, w)
	I = bk ^ em
	X = (I<<(uint(c)%64) | I&d<<(uint(e)%64) | (I&f<<(uint(g)%64) | I&h<<(uint(i)%64)) | (int64(uint64(I)>>(uint(i)%64))&h | int64(uint64(I)>>(uint(g)%64))&f | (int64(uint64(I)>>(uint(e)%64))&d | int64(uint64(I)>>(uint(c)%64))))) * B
	J = ej ^ (I*C ^ (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))))
	Y = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * B
	x = Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64)))) ^ J*C
	Z = (x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(Z<<(uint(c)%64)|Z&d<<(uint(e)%64)|(Z&f<<(uint(g)%64)|Z&h<<(uint(i)%64))|(int64(uint64(Z)>>(uint(i)%64))&h|int64(uint64(Z)>>(uint(g)%64))&f|(int64(uint64(Z)>>(uint(e)%64))&d|int64(uint64(Z)>>(uint(c)%64))))^x*bm, x)
	K = bk ^ ek
	aa = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * B
	L = el ^ (K*C ^ (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))))
	ab = (L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))) * B
	p = ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64)))) ^ L*C
	ac = (p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))) * bl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(ac<<(uint(c)%64)|ac&d<<(uint(e)%64)|(ac&f<<(uint(g)%64)|ac&h<<(uint(i)%64))|(int64(uint64(ac)>>(uint(i)%64))&h|int64(uint64(ac)>>(uint(g)%64))&f|(int64(uint64(ac)>>(uint(e)%64))&d|int64(uint64(ac)>>(uint(c)%64))))^p*bm, p)
	cB = 4
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = eV + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bw) <= uint32(bv) {
		bc = bv
		bS = cB
		goto n
	}
	j = l1 + 12
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = bv
aG:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eW+ao))))
	bx = cC + -9
	if 25 < uint32(bx) {
		goto y
	}
	if int32(1)<<(uint(bx)%32)&8388627 != 0 {
		goto aH
	}
	if bx != 25 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao
	cD = 48
	q = b + cD
	eX = m.G0
	k = eX - cD
	m.G0 = k
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn2927(m, k+24, cE, a0, eY, l1, 0)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(k)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gr
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if eZ != 1 {
		goto aI
	}
	gs = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = gt
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a1
B:
	m.G0 = k + 48
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cI != -1 {
		dq = cH
		dr = cI
		co = bn
		ds = aD
		goto x
	}
	if aD == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bn
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(bn), base.I32_wrap_i64(int64(uint64(bn)>>32)), a2)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ == -1 {
		goto aJ
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = e1
	n = cJ
	s = e2
	t = base.I32_wrap_i64(int64(uint64(en) >> 32))
	u = base.I32_wrap_i64(en)
	goto b
J:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	br = eK + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aZ) <= uint32(br) {
		bt = br
		goto aK
	}
	cv = b + 100
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = br
aL:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(eL+an))))
	cw = bs + -9
	if 23 < uint32(cw) {
		goto u
	}
	if int32(1)<<(uint(cw)%32)&8388627 == 0 {
		goto u
	}
	cx = an + 1
	if aZ != cx {
		an = cx
		goto aL
	}
	bt = aZ
aK:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bt
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eM != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
P:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+112, eA, eB, eC, l1, base.B2i32(eD == 2))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE != 0 {
		goto aM
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eI
	P = eG
	d6 = eF
	bj = eH
	goto t
L:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = aA + 5
	ah = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = aA + 4
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ez = base.B2i32(uint32(N) <= uint32(aC))
	if uint32(N) <= uint32(aC) {
		goto k
	}
	if uint32(ah) <= uint32(aY) {
		goto ay
	}
	goto k
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = aV + 4
	af = aV + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = aV + 3
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ey = base.B2i32(uint32(ag) <= uint32(az))
	if uint32(ag) <= uint32(az) {
		goto j
	}
	if uint32(af) <= uint32(aW) {
		goto aA
	}
	goto j
M:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = aS + 4
	ad = aS + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = aS + 3
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ex = base.B2i32(uint32(ae) <= uint32(ay))
	if uint32(ae) <= uint32(ay) {
		goto i
	}
	if uint32(ad) <= uint32(aT) {
		goto aC
	}
	goto i
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == -1 {
		P = cs
		d6 = cr
		bj = ct
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	goto a
aJ:
	a3 = Fn2953(m, b+160)
	a = m.M
	cL = 6
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(a2) < uint32(bz) {
		goto aN
	}
	aE = a2
	aF = cL
	aG = aD
	aH = y
	aI = y
	goto p
aO:
	bc = bw
	bS = cB
	goto n
aH:
	cK = ao + 1
	if bw != cK {
		ao = cK
		goto aG
	}
	goto aO
aI:
	gu = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gv
	if uint32(a0) <= uint32(a1) {
		by = a1
		goto C
	}
	ap = a1
aP:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cE+ap))))
	switch e0 + -9 {
	case 0, 1, 4, 23:
		goto aQ
	default:
	case 49:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	cG = ap
aS:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cG
	goto B
aR:
	gw = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	cG = by
	goto aS
aT:
	by = a0
	goto C
aQ:
	cF = ap + 1
	if a0 != cF {
		ap = cF
		goto aP
	}
	goto aT
aN:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = a2
aU:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e3+bA))))
	cN = cM + -9
	if 23 < uint32(cN) {
		goto aV
	}
	if int32(1)<<(uint(cN)%32)&8388627 != 0 {
		goto aW
	}
aV:
	bB = b + 48
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cO == 0 {
		goto aX
	}
	e4 = cO + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e4)
	Fn2924(m, bB, l1, cM)
	a = m.M
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e6 = e5 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e6)
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cQ != -1 {
		eo = *(*int64)(unsafe.Add(a, uint32(b)+56))
		e8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
		aE = e8
		aF = cQ
		aG = cP
		aH = base.I32_wrap_i64(int64(uint64(eo) >> 32))
		aI = base.I32_wrap_i64(eo)
		goto p
	}
	Fn2931(m, ai, a3, cP)
	a = m.M
aZ:
	l = b + 48
	e9 = m.G0
	z = e9 - 32
	m.G0 = z
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(aq) <= uint32(bD) {
		cV = bD
		goto D
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = bD
a0:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+ar))))
	switch cS + -9 {
	case 0, 1, 4, 23:
		goto a1
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto a2
	case 35:
		goto a3
	default:
	}
	if cS == 125 {
		goto a4
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = 9
c:
	m.G0 = z + 32
	cW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cX == -1 {
		goto a5
	}
	r = cW
	n = cX
	s = a4
	t = base.I32_wrap_i64(int64(uint64(aR) >> 32))
	u = base.I32_wrap_i64(aR)
	goto b
a6:
	aE = bz
	aF = cL
	aG = aD
	aH = y
	aI = y
	goto p
aW:
	bC = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bC
	if bz != bC {
		bA = bC
		goto aU
	}
	goto a6
aX:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 22
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = e7
	goto aY
E:
	if cT == 125 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	goto c
a8:
	cV = aq
	goto D
a1:
	bH = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bH
	if aq != bH {
		ar = bH
		goto a0
	}
	goto a8
a4:
	*(*int64)(unsafe.Add(a, uint32(l))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ar + 1
	goto c
a3:
	bE = ar + 1
	if uint32(aq) <= uint32(bE) {
		bG = bE
		goto F
	}
	O = bE
a9:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cR+O))))
	bF = cT + -9
	if 25 < uint32(bF) {
		goto E
	}
	if int32(1)<<(uint(bF)%32)&8388627 != 0 {
		goto ba
	}
	if bF != 25 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	Fn2928(m, z+12, j, l1)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if fa != -1 {
		fb = *(*int32)(unsafe.Add(a, uint32(z)+28))
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = fb
		gy = *(*int64)(unsafe.Add(a, uint32(z)+20))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = gy
		gz = *(*int64)(unsafe.Add(a, uint32(z)+12))
		*(*int64)(unsafe.Add(a, uint32(l))) = gz
		goto c
	}
	gA = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	goto c
bb:
	bG = aq
	goto F
ba:
	cU = O + 1
	if uint32(cU) < uint32(aq) {
		O = cU
		goto a9
	}
	goto bb
a7:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l))) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	goto c
a5:
	if a4 == 2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aR
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2943(m, b+48, b+112, base.I32_wrap_i64(aR), base.I32_wrap_i64(int64(uint64(aR)>>32)), a5)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cY != -1 {
		ep = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fc = *(*int32)(unsafe.Add(a, uint32(b)+64))
		fd = *(*int32)(unsafe.Add(a, uint32(b)+52))
		r = fc
		n = cY
		s = fd
		t = base.I32_wrap_i64(int64(uint64(ep) >> 32))
		u = base.I32_wrap_i64(ep)
		goto b
	}
	a6 = Fn2953(m, b+8)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a5) < uint32(bI)) {
		db = a5
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = a5
bc:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(fe+bJ))))
	c0 = cZ + -9
	if 23 < uint32(c0) {
		goto bd
	}
	if int32(1)<<(uint(c0)%32)&8388627 != 0 {
		goto be
	}
bd:
	bK = b + 48
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if c1 == 0 {
		goto bf
	}
	ff = c1 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(ff)
	Fn2924(m, bK, l1, cZ)
	a = m.M
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fh = fg + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fh)
bg:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c3 != -1 {
		eq = *(*int64)(unsafe.Add(a, uint32(b)+56))
		fj = *(*int32)(unsafe.Add(a, uint32(b)+64))
		a7 = fj
		a8 = c3
		a9 = c2
		ba = base.I32_wrap_i64(int64(uint64(eq) >> 32))
		bb = base.I32_wrap_i64(eq)
		goto z
	}
	Fn2931(m, ai, a6, c2)
	a = m.M
	goto aZ
bh:
	db = bI
	goto A
be:
	bL = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bL
	if bI != bL {
		bJ = bL
		goto bc
	}
	goto bh
bf:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 22
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = fi
	goto bg
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if dG != 0 {
		goto bi
	}
	bg = an
	av = 22
	bh = aZ
	bq = ei
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if fZ == 0 {
		goto G
	}
	if 9 < uint32(av) {
		goto G
	}
	if int32(1)<<(uint(av)%32)&888 != 0 {
		goto bj
	}
G:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f0
	gI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gJ
	Fn284(m, b+8)
	a = m.M
	goto a
H:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gO
	Fn2937(m, b+48, b+112)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f1 == 0 {
		goto bk
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gS
	bi = b + 92
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d5 = 0
	f3 = m.G0
	o = f3 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d5
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f4 + 524476
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = o
	f5 = Fn438(m, b+112, o+12)
	a = m.M
	if f5 == d5 {
		goto bl
	}
	b9 = m.G1
	Fn223(m, b9+461977, 55, o+31, b9+524500, b9+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dH = -1
	fI = dG + dH
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fI)
	Fn2924(m, b+112, l1, bs)
	a = m.M
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dI = fJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dI)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dJ != dH {
		fK = *(*int32)(unsafe.Add(a, uint32(b)+128))
		gG = *(*int64)(unsafe.Add(a, uint32(b)+120))
		bg = fK
		av = dJ
		bh = bZ
		bq = gG
		goto q
	}
	A = b + 8
	bd = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if uint32(bd) < 9 {
		goto bm
	}
	dK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dK != bd {
		b0 = dK
		goto bn
	}
	Fn2935(m, A)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = fL
bn:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b0 + 1
	fM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(fM+b0<<2))) = bZ
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b2) < uint32(dO) {
		goto bp
	}
	ak = b2
	al = 3
	am = y
d:
	bg = ak
	av = al
	bh = am&255<<8 | 1
	bq = ei
	goto q
bm:
	dL = b + 12
	if bd == 8 {
		goto bq
	}
	b1 = b + 44
	dM = bd
	dN = dL
br:
	*(*int32)(unsafe.Add(a, uint32(dN+dM<<2))) = bZ
	fP = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = fP + 1
	goto bo
bq:
	Fn2935(m, A)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b1 = dL
	dM = fN
	dN = fO
	goto br
bp:
	dP = b + 12
	dQ = b2
	as = dO
	b3 = dI
	at = y
bs:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = dQ
bt:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+au))))
	switch dS + -9 {
	case 0, 1, 4, 23:
		goto bu
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bv
	case 35:
		goto bw
	default:
	}
	if dS == 93 {
		goto bx
	}
bv:
	ak = au
	al = 8
	am = at
	goto d
by:
	ak = b8
	al = 3
	am = aK
	goto d
I:
	if aK != 93 {
		goto bz
	}
	ak = aJ
	al = 19
	am = at
	goto d
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = au + 1
	goto H
bw:
	be = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	dT = 6
	if uint32(as) <= uint32(be) {
		ak = be
		al = dT
		am = at
		goto d
	}
	aJ = be
bA:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dR+aJ))))
	dU = aK + -9
	if 23 < uint32(dU) {
		goto I
	}
	if int32(1)<<(uint(dU)%32)&8388627 == 0 {
		goto I
	}
	b5 = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b5
	if as != b5 {
		aJ = b5
		goto bA
	}
	ak = as
	al = dT
	am = at
	goto d
bB:
	ak = as
	al = 3
	am = at
	goto d
bu:
	b4 = au + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b4
	if as != b4 {
		au = b4
		goto bt
	}
	goto bB
bz:
	if b3&255 != 0 {
		goto bC
	}
	dY = aJ
	dZ = 22
bD:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = dY
	av = dZ
	bh = fT
	bq = gH
	goto q
bE:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(bf) < 9 {
		goto bF
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d1 != bf {
		b6 = d1
		goto bG
	}
	Fn2935(m, b+8)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = fU
bG:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fV+b6<<2))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6 + 1
bH:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b8) < uint32(d4) {
		dQ = b8
		as = d4
		b3 = dW
		at = aK
		goto bs
	}
	goto by
bC:
	dV = -1
	fQ = b3 + dV
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(fQ)
	Fn2924(m, b+112, l1, aK)
	a = m.M
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dW = fR + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dX == dV {
		goto bE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dY = fS
	dZ = dX
	goto bD
bF:
	if bf != 8 {
		d2 = bf
		b7 = b + 44
		d3 = dP
		goto bI
	}
	Fn2935(m, b+8)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d2 = fW
	b7 = dP
	d3 = fX
bI:
	*(*int32)(unsafe.Add(a, uint32(d3+d2<<2))) = d0
	fY = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fY + 1
	goto bH
bj:
	Fn2936(m, b+112)
	a = m.M
	goto H
bk:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f8
	goto a
bJ:
	Fn659(m, b+112)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gV
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f7
	goto a
bl:
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = f6
	gT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(bi))) = 2
	m.G0 = o + 32
	goto bJ
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	goto a
ai:
	if uint32(P) < 2 {
		goto bK
	}
	ca = m.Env.PyUnicode_New(m, P, int32(127))
	a = m.M
	if ca == 0 {
		goto bL
	}
	d8 = m.Env.PyUnicode_DATA(m, ca)
	a = m.M
	if P == 0 {
		goto bM
	}
	base.MemoryCopy(m, d8, bj, P)
bM:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(d8+P))) = uint8(ga)
	cb = ca
	goto m
bL:
	gc = m.G1
	Fn167(m, gc+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	d9 = m.Env.PyUnicode_FromStringAndSize(m, bj, P)
	a = m.M
	if d9 != 0 {
		cb = d9
		goto m
	}
	gb = m.G1
	Fn167(m, gb+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cc = N
	goto ad
l:
	aw = 6
	ax = cc
	goto e
ae:
	ea = 6
	goto af
ag:
	eb = aY
	goto ah
W:
	ch = ag
	goto X
s:
	aL = 6
	aM = ch
	goto g
Y:
	ed = 6
	goto Z
aa:
	ee = aW
	goto ab
Q:
	ck = ae
	goto R
r:
	aN = 6
	aO = ck
	goto f
S:
	eg = 6
	goto T
U:
	eh = aT
	goto V
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2910(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2911(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2912(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2917(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2918(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2922(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2923(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2924(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn3424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, c, F, o, G, p, H, r, I, q, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, d, g, j, s, t, W, X, Y, k int32
	var u, v, Z, aa, ab, e, h, l, w, x, ac, ad, ae, af, ag, ah int32
	var f, y, z, A, ai, aj, B, C, D, i, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, n int32
	var av, aw int64
	E = m.G0
	b = E - 192
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 96
	F = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, F+210722, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if H != 0 {
		f = 1
	} else {
		r = c + 8
		I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if I&128 != 0 {
			X = m.G1
			Y = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, X+75296, 3)
			a = m.M
			if Y != 0 {
				f = 1
			} else {
				av = *(*int64)(unsafe.Add(a, uint32(l1)))
				k = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(k)
				*(*int64)(unsafe.Add(a, uint32(b)+20)) = av
				u = m.G1
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = u + 521948
				aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+44)) = aw
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
				v = b + 20
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
				Z = Fn840(m, v, u+210005, 6)
				a = m.M
				if Z != 0 {
					f = k
				} else {
					aa = m.G1
					ab = Fn840(m, b+20, aa+209496, 2)
					a = m.M
					if ab != 0 {
						f = k
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
						e = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+188)) = e + 533660
						*(*int32)(unsafe.Add(a, uint32(b)+180)) = e + 534292
						*(*int32)(unsafe.Add(a, uint32(b)+176)) = c + 72
						h = e + 534124
						*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+168)) = c + 81
						*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+160)) = c + 80
						*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+152)) = c + 79
						l = e + 534156
						*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
						*(*int32)(unsafe.Add(a, uint32(b)+144)) = c + 48
						*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
						*(*int32)(unsafe.Add(a, uint32(b)+136)) = c + 40
						*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+128)) = c + 78
						*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+120)) = c + 77
						*(*int32)(unsafe.Add(a, uint32(b)+116)) = e + 533332
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = c + 32
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = c + 24
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = e + 534276
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = c + 82
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = e + 533644
						w = 56
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + w
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 76
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 75
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = e + 533892
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 74
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 16
						*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 52
						x = 17
						ac = Fn947(m, b+36, e+209741, 6, e+534308, x, b+w, x)
						a = m.M
						if ac != 0 {
							f = k
						} else {
							ad = m.G1
							ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
							af = *(*int32)(unsafe.Add(a, uint32(b)+40))
							ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
							ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, ad+75299, 2)
							a = m.M
							f = ah
						}
					}
				}
			}
		} else {
			q = 1
			J = m.G1
			K = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, J+75293, 3)
			a = m.M
			if K != 0 {
				f = q
			} else {
				L = m.G1
				N = *(*int32)(unsafe.Add(a, uint32(l1)))
				O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				P = *(*int32)(unsafe.Add(a, uint32(O)+12))
				Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+210005, 6)
				a = m.M
				if Q != 0 {
					f = q
				} else {
					R = m.G1
					S = *(*int32)(unsafe.Add(a, uint32(l1)))
					T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					U = *(*int32)(unsafe.Add(a, uint32(T)+12))
					V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, R+209496, 2)
					a = m.M
					if V != 0 {
						f = q
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
						d = m.G1
						*(*int32)(unsafe.Add(a, uint32(b)+188)) = d + 533660
						*(*int32)(unsafe.Add(a, uint32(b)+180)) = d + 534292
						*(*int32)(unsafe.Add(a, uint32(b)+176)) = c + 72
						g = d + 534124
						*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+168)) = c + 81
						*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+160)) = c + 80
						*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+152)) = c + 79
						j = d + 534156
						*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+144)) = c + 48
						*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+136)) = c + 40
						*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+128)) = c + 78
						*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+120)) = c + 77
						*(*int32)(unsafe.Add(a, uint32(b)+116)) = d + 533332
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = c + 32
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = c + 24
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = d + 534276
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = c + 82
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = d + 533644
						s = 56
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + s
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 76
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 75
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + 533892
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 74
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + 16
						*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 36
						t = 17
						W = Fn947(m, l1, d+209741, 6, d+534308, t, b+s, t)
						a = m.M
						f = W
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(f)
	y = m.G2
	z = m.G1
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(A)
	ai = Fn302(m, b+12, z+210732, 5, c+84, y+390)
	a = m.M
	aj = Fn302(m, ai, z+210737, 11, b+8, y+391)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	D = B | C
	if B != A {
		n = D
	} else {
		if C&1 != 0 {
			n = D
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(aj)))
			ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
			if ak&128 != 0 {
				aq = m.G1
				ar = *(*int32)(unsafe.Add(a, uint32(i)))
				as = *(*int32)(unsafe.Add(a, uint32(i)+4))
				at = *(*int32)(unsafe.Add(a, uint32(as)+12))
				au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, aq+208778, 1)
				a = m.M
				n = au
			} else {
				al = m.G1
				am = *(*int32)(unsafe.Add(a, uint32(i)))
				an = *(*int32)(unsafe.Add(a, uint32(i)+4))
				ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
				ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, al+75474, 2)
				a = m.M
				n = ap
			}
		}
	}
	m.G0 = b + 192
	return n & 1
}
