import socket, threading, unittest, time
from bridge import Parser, STOP, CONNECT, CLEAR, valid, session, MAGIC, ensure_idle
from functools import reduce
from operator import xor

def idle():
    p=bytes([0,0,0,13,80,0,0,0,0,0,0,0,0,0,0,42])
    return b'\xfa'+p+bytes([reduce(xor,p,0)%240])+b'\xf8'

class FakeSerial:
    def __init__(self):self.sent=[]
    def write(self,b):self.sent.append(b);return len(b)
    def read(self,n):time.sleep(.01);return idle()
    def reset_input_buffer(self):pass

class Tests(unittest.TestCase):
    def test_fragment_heartbeat(self):
        p=Parser(10)
        self.assertEqual(list(p.feed(b'\0'+CONNECT[:4])),[None])
        self.assertEqual(list(p.feed(CONNECT[4:]+b'\0'+STOP)),[CONNECT,None,STOP])
    def test_idle(self):self.assertTrue(ensure_idle(FakeSerial(),.3))
    def test_timeout(self):
        a,b=socket.socketpair();ser=FakeSerial();errors=[]
        def run():
            try:session(a,ser,.12)
            except OSError as e:errors.append(str(e))
            finally:a.close()
        t=threading.Thread(target=run);t.start()
        self.assertEqual(b.recv(len(MAGIC)),MAGIC)
        b.sendall(b'\0'+CONNECT)
        b.settimeout(.5)
        while b.recv(1024):pass
        t.join(1);b.close();self.assertIn(CONNECT,ser.sent);self.assertEqual(ser.sent[-1],STOP);self.assertEqual(errors,['PC heartbeat missing'])
    def _clear(self, active):
        a,b=socket.socketpair();ser=FakeSerial();errors=[]
        if active:
            orig=ser.read
            count=[0]
            def read(n):
                f=orig(n);count[0]+=1
                if count[0]>2:
                    p=bytearray(f[1:-2]);p[0]=10;p[1]=20;p[2]=200
                    return b'\xfa'+p+bytes([reduce(xor,p,0)%240])+b'\xf8'
                return f
            ser.read=read
        def run():
            try:session(a,ser,.5)
            except OSError as e:errors.append(str(e))
            finally:a.close()
        t=threading.Thread(target=run);t.start();b.settimeout(1)
        def exact(n):
            out=b''
            while len(out)<n:
                x=b.recv(n-len(out))
                if not x:raise EOFError()
                out+=x
            return out
        self.assertEqual(exact(len(MAGIC)),MAGIC)
        f=exact(19)
        if active:
            while f[1]!=10:f=exact(19)
        b.sendall(b'\0'+CLEAR)
        if active:
            while b.recv(1024):pass
        else:
            deadline=time.monotonic()+.4
            while CLEAR not in ser.sent and time.monotonic()<deadline:time.sleep(.01)
        b.close();t.join(1)
        self.assertFalse(t.is_alive())
        if active:
            self.assertNotIn(CLEAR,ser.sent);self.assertIn('CLEAR requires fresh idle state',errors)
        else:self.assertIn(CLEAR,ser.sent)
        self.assertEqual(ser.sent[-1],STOP)
    def test_clear_idle(self):self._clear(False)
    def test_clear_active_rejected(self):self._clear(True)
if __name__=='__main__':unittest.main()
