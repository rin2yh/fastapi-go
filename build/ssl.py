"""Stands in for ssl in the guest, which has no sockets: TLS belongs to the Go host. Holds the names libraries import."""


class SSLError(OSError):
    pass


class SSLZeroReturnError(SSLError):
    pass


class SSLWantReadError(SSLError):
    pass


class SSLWantWriteError(SSLError):
    pass


class SSLSyscallError(SSLError):
    pass


class SSLEOFError(SSLError):
    pass


class CertificateError(SSLError):
    pass


SSLCertVerificationError = CertificateError


class _Unavailable:
    def __init__(self, *args, **kwargs):
        raise NotImplementedError("TLS is handled by the Go host")


class SSLContext(_Unavailable):
    pass


class SSLObject(_Unavailable):
    pass


class SSLSocket(_Unavailable):
    pass


class MemoryBIO(_Unavailable):
    pass


def create_default_context(*args, **kwargs):
    raise NotImplementedError("TLS is handled by the Go host")
