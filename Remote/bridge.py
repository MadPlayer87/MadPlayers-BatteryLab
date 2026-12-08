#!/usr/bin/env python3
"""BatteryLab guarded TCP bridge for Linux; requires python3-serial.
Only trusted LAN / explicit client IPv4. No cryptographic authentication.
"""
import argparse
import logging
import select
import socket
import time
from functools import reduce
from operator import xor

MAGIC = b'BLBRIDGE1\n'
STOP = bytes.fromhex('FA 02 00 00 00 00 00 00 02 F8')
CONNECT = bytes.fromhex('FA 05 00 00 00 00 00 00 05 F8')
CLEAR = bytes.fromhex('FA 08 00 00 00 00 00 00 08 F8')
ALLOWED = {1, 2, 5, 6, 8, 0x21}

def valid(frame, size):
    return len(frame) == size and frame[0] == 0xfa and frame[-1] == 0xf8 and reduce(xor, frame[1:-2], 0) % 240 == frame[-2]

class Parser:
    def __init__(self, size):
        self.size = size
        self.buf = bytearray()
    def feed(self, data):
        self.buf.extend(data)
        while self.buf:
            if self.buf[0] != 0xfa:
                x = self.buf.pop(0)
                if self.size == 10 and x == 0:
                    yield None  # heartbeat only outside a complete device frame
                continue
            if len(self.buf) < self.size:
                break
            frame = bytes(self.buf[:self.size])
            if not valid(frame, self.size):
                del self.buf[0]
                continue
            del self.buf[:self.size]
            yield frame

def write(ser, frame):
    if ser.write(frame) != len(frame):
        raise OSError('Serial short write')

def ensure_idle(ser, seconds=15):
    """Stop locally; require 2 valid idle samples, otherwise refuse next session."""
    parser = Parser(19)
    ser.reset_input_buffer()
    deadline = time.monotonic() + seconds
    last = -100.; idle = 0
    while time.monotonic() < deadline:
        now = time.monotonic()
        if now - last >= 1:
            write(ser, CONNECT)
            write(ser, STOP)
            last = now
        for f in parser.feed(ser.read(1024)):
            if f[1] == 100:
                continue
            idle = idle + 1 if f[1] <= 2 and f[2]*240+f[3] <= 5 else 0
            if idle >= 2:
                return True
    return False

def session(conn, ser, timeout=5):
    try:
        _session(conn, ser, timeout)
    finally:
        try:
            write(ser, STOP)
        except OSError:
            logging.exception("LOCAL STOP FAILED; physically inspect tester")

def _session(conn, ser, timeout):
    conn.settimeout(.4)
    conn.sendall(MAGIC)
    tx, rx = Parser(10), Parser(19)
    beat = valid_rx = time.monotonic()
    idle_count = 0
    ready = False
    last_idle = False
    ser.reset_input_buffer()
    write(ser, CONNECT)
    write(ser, STOP)
    while True:
        now = time.monotonic()
        if now-beat > timeout:
            raise TimeoutError('PC heartbeat missing')
        if now-valid_rx > 8:
            raise TimeoutError('No valid tester samples')
        if select.select([conn], [], [], 0)[0]:
            data = conn.recv(4096)
            if not data:
                return
            for f in tx.feed(data):
                if f is None:
                    beat = time.monotonic()
                elif f[1] in ALLOWED:
                    # No forwarding new START after heartbeat expired.
                    if f[1] in (1, 0x21) and (not ready or time.monotonic()-beat > timeout or time.monotonic()-valid_rx > 5):
                        raise TimeoutError('Missing fresh readiness or heartbeat')
                    if f[1] == 8:
                        if f != CLEAR or not ready or not last_idle or time.monotonic()-beat > timeout or time.monotonic()-valid_rx > 5:
                            raise TimeoutError('CLEAR requires fresh idle state')
                        last_idle = False
                    if f[1] in (1, 0x21):
                        last_idle = False
                    # On disconnect we keep the serial protocol active until local STOP confirmation.
                    if f[1] == 6:
                        return
                    write(ser, f)
        for f in rx.feed(ser.read(1024)):
            if f[1] != 100:
                valid_rx = time.monotonic()
                last_idle = f[1] <= 2 and f[2]*240+f[3] <= 5
                if not ready:
                    idle_count = idle_count + 1 if f[1] <= 2 and f[2]*240+f[3] <= 5 else 0
                    ready = idle_count >= 2
            if ready or f[1] == 100:
                conn.sendall(f)

def serve(args):
    import serial
    with serial.Serial(args.device, 9600, bytesize=8, parity='E', stopbits=1,
                       timeout=.05, write_timeout=.4, xonxoff=False, rtscts=False,
                       dsrdtr=False, exclusive=True) as ser:
        # Match Windows DCB: hardware handshakes off; no DTR/RTS assertion.
        ser.dtr = False
        ser.rts = False
        with socket.socket() as server:
            server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            server.bind((args.bind, args.port))
            server.listen(1)
            while True:
                if not ensure_idle(ser):
                    logging.error('STOP not confirmed; refusing new connection; inspect device')
                    continue
                logging.info('Idle confirmed. Listening %s:%d', args.bind, args.port)
                conn, address = server.accept()
                with conn:
                    if address[0] != args.allow:
                        logging.warning('Rejected %s', address[0]); continue
                    # Reconfirm after idle waiting; user may have started tester manually.
                    try:
                        # Send STOP immediately before accepting a new PC session; no replay.
                        write(ser, STOP)
                        session(conn, ser)
                    except (OSError, TimeoutError) as err:
                        logging.warning('Session ended: %s', err)
                    finally:
                        try:
                            write(ser, STOP)
                        except OSError:
                            logging.exception('LOCAL STOP FAILED; physically inspect tester')
                        # Next iteration retries STOP and confirms idle before accepting a new connection.

if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--device', required=True, help='e.g. /dev/serial/by-id/...')
    p.add_argument('--allow', required=True, help='single allowed Windows PC IPv4')
    p.add_argument('--bind', default='0.0.0.0')
    p.add_argument('--port', type=int, default=5000)
    logging.basicConfig(level=logging.INFO, format='%(asctime)s %(levelname)s %(message)s')
    serve(p.parse_args())
