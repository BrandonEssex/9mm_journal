# Opens 9mm in a real Windows console, presses keys, and reads the screen.
import os, sys, tempfile, threading, time
import pyte
from winpty import PtyProcess

pages = tempfile.mkdtemp()
os.environ["JOURNAL_9MM"] = pages
screen = pyte.Screen(80, 24)
stream = pyte.Stream(screen)
p = PtyProcess.spawn([sys.argv[1]], dimensions=(24, 80))


def read():
    try:
        while True:
            stream.feed(p.read(4096))
    except EOFError:
        pass


threading.Thread(target=read, daemon=True).start()


def see(*want, not_=()):
    end = time.time() + 15
    while time.time() < end:
        now = "\n".join(screen.display)
        if all(w in now for w in want) and not any(w in now for w in not_):
            return
        time.sleep(0.1)
    sys.exit(f"wanted {want}, not {not_}, on:\n{now}")


def page():
    day = [f for f in os.listdir(pages) if f[:1].isdigit()]
    return open(os.path.join(pages, day[0]), encoding="utf-8", newline="").read() if day else ""


see("today", "scrap", "week", "Type something")
p.write("fix the tap +kitchen\r")
see("▬▸ fix the tap", "+kitchen", "⊕")
p.write("- it drips\r")
see("–  it drips")
p.write("\x1b[A")
time.sleep(0.3)
p.write("\x1b[A")
see("▌ ▬▸ fix the tap")
p.write(" ")
see("▯", not_=("▬▸",))
assert page() == "x fix the tap +kitchen\n– it drips\n", page()
p.write("\x1a")  # ctrl+z
see("▬▸ fix the tap")
p.write("\x1b[B")  # past the note, tab goes under it
time.sleep(0.3)
p.write("\t")
time.sleep(0.3)
p.write("buy a washer\r")
see("     ▬▸ buy a washer", "shift+tab")
p.write("\x1b[Zcall Sam\r\x1b")  # shift+tab
see("\n   ▬▸ call Sam")
assert page() == "• fix the tap +kitchen\n– it drips\n  • buy a washer\n• call Sam\n", page()
time.sleep(0.3)
p.write("\x1b[200~plan\r\ttile\r\t\tgreen\rmilk\r\x1b[201~")  # a paste, the way a terminal sends it
see("\n   ▬▸ plan", "\n     ▬▸ tile", "\n       ▬▸ green", "\n   ▬▸ milk")
p.write("\x1a")
see("call Sam", not_=("plan", "milk", "tile"))
p.write("eggs\r\tbrown\rbread\r")  # and without the marks around it
see("\n   ▬▸ eggs", "\n     ▬▸ brown", "\n   ▬▸ bread")
p.write("\x1a")
see("call Sam", not_=("eggs", "bread", "brown"))
p.write("\x1b[Z")  # shift+tab
see("shift+arrows")
p.write("tile")
see("tile")
p.write("\x1b[D\x1b[1;2C\x1b[1;2C")  # left onto the word, then shift+right twice
see("\n   tile")
p.write("\x06drip")  # ctrl+f
see("find › drip", "it drips", not_=("tile",))
print("\n".join(screen.display))
p.write("\x03")
for _ in range(50):
    if not p.isalive():
        break
    time.sleep(0.1)
else:
    sys.exit("ctrl+c didn't close it")
print("ok")
