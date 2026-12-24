# Runs in the debugger inside a fork. At a write of the watched variable it prints how many packets the server had, the line, and
# what the writing thread was working on: FROM with what it last read, or NOT with the reason why that cannot be said.
# The shim notes for each thread its last input and its last wait, each with the stack at that moment (struct note in
# shim/shim.c). The return address of a call that is not over still stands in its place on the stack. So:
# the write belongs to the input if both were made in one call that began after the wait. A timer's work does not.
# shortcut: a server that reads from several clients first and works for them afterwards, in one call, is not told apart.
import ctypes, struct

HEAD, SLOTS, RING, NOTE = 4096, 63, 1 << 20, 8192
BEYOND = -1  # so far out on the stack that it was not noted: calls that never end

class Note:
    def __init__(self, area, slot, what):
        area.seek(HEAD + SLOTS * RING + (2 * slot + what) * NOTE)
        b = area.read(NOTE)
        self.pos, self.sp, self.size, self.kind, got, self.polled = struct.unpack_from("<QQqIHH", b)
        self.who, self.data, self.stack = b[32:64], b[64:192], b[192:192 + got]
    def word(self, at):
        i = at - self.sp
        return None if i < 0 else BEYOND if i + 8 > len(self.stack) else struct.unpack_from("<Q", self.stack, i)[0]

def sp(frame):
    return int(frame.read_register("rsp")) & (1 << 64) - 1

def functions(pc):
    """The functions that are inlined around an address, and the one that holds them all."""
    found, block = [], gdb.block_for_pc(pc - 1)
    while block and not block.is_static and not block.is_global:
        if block.function:
            found.append((block.start, block.end, str(block.function)))
        block = block.superblock
    return (set(found[:-1]), found[-1]) if found else (set(), None)

def together(read, wait):
    """Were the write, here, and the read made in one call that began after the wait?"""
    calls, frame = [], gdb.newest_frame()  # of each call under way: where its return address is, and the address
    inner, below = frame.pc(), sp(frame) - 8  # where the call in question is now, and where what it calls returns to
    while frame and frame.older():
        if frame.type() != gdb.INLINE_FRAME:
            calls.append((sp(frame.older()) - 8, frame.older().pc()))
        frame = frame.older()
    if frame:
        calls.append((None, None))  # the outermost: it was there all the time
    for at, to in calls:
        if at is None or read.word(at) in (to, BEYOND):
            break
        inner, below = to, at
    else:
        return False
    if at is not None and wait.word(at) not in (to, BEYOND):
        return True
    # That call was there at the wait too, so it is the server's loop. But a function that is inlined in it can hold both.
    was, idle = read.word(below), wait.word(below)
    if not was or not idle or BEYOND in (was, idle):
        return False
    (now, a), (was, b), (idle, c) = functions(inner), functions(was), functions(idle)
    return a is not None and a == b == c and bool(now & was - idle)

def whose():
    with open(AREA, "rb") as area:
        head = area.read(HEAD)
        used = min(struct.unpack_from("<I", head, 8)[0], SLOTS)
        tids = [struct.unpack_from("<I", head, 64 + 64 * i + 16)[0] for i in range(used)]
        notes = [(Note(area, i, 0), Note(area, i, 1)) for i in range(used)]
    me = gdb.selected_thread().ptid[1]
    if me not in tids:
        return "NOT that thread has not been recorded"
    slot = len(tids) - 1 - tids[::-1].index(me)
    read, wait = notes[slot]
    if any(r.pos and r.polled and not w.pos for i, (r, w) in enumerate(notes) if i != slot):
        return "NOT the threads of this server read requests for each other"
    if not read.pos:
        return "NOT the thread that wrote has read nothing from a client since the snapshot before"
    if wait.pos > read.pos:
        return "NOT the thread that wrote had waited for new work since it last read something: a timer, or another thread's request"
    if (wait.pos or read.polled) and not together(read, wait):
        return "NOT the write does not belong to what that thread read last: a timer, or another thread's request"
    return "FROM %c %d %s %s" % (read.kind, read.size, read.who.hex(), read.data[:max(read.size, 0)].hex() or "-")

def alone():
    """Is this thread the only one that wrote? The debugger looks a moment after a write, and by then another thread can have
    written too: its value would be put down to this thread. The processor notes the hit for each thread, in debug register 6."""
    peek = ctypes.CDLL(None).ptrace
    peek.restype, peek.argtypes = ctypes.c_long, [ctypes.c_long, ctypes.c_long, ctypes.c_void_p, ctypes.c_void_p]
    hit = [t.ptid[1] for t in gdb.selected_inferior().threads() if peek(3, t.ptid[1], 848 + 6 * 8, None) & 15]  # PTRACE_PEEKUSER
    return hit == [gdb.selected_thread().ptid[1]]

def wrote():
    print("GIVEN %d" % struct.unpack("<Q", open(SEEN, "rb").read())[0])
    pc = gdb.newest_frame().pc() - 1  # a debug register stops the thread after the write
    at, block = gdb.find_pc_line(pc), gdb.block_for_pc(pc)
    while block and not block.function:
        block = block.superblock
    if at.symtab and block:
        print("AT %s\t%s:%d" % (block.function.print_name, at.symtab.filename, at.line))
    if not alone():
        print("BOTH")
    try:
        print(whose())
    except (gdb.error, struct.error, OSError) as why:
        print("NOT the debugger cannot tell: %s" % str(why).replace("\n", " "))
