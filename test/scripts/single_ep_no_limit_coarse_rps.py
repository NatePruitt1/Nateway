import sys
import subprocess
from pathlib import Path
import shutil

if __name__ == "__main__":
    if(len(sys.argv) < 2):
        print("Must provide either \"tester\" or \"testee\"")
        sys.exit(-1)

    if(sys.argv[1].lower() == "tester"):
        if(len(sys.argv) < 4):
            print("Must provide the format tester/testee target_hostname base_rps rps_increment_size increments")
        hostname = sys.argv[2]
        rps_base = int(sys.argv[3])
        rps_inc = int(sys.argv[4])
        increments = int(sys.argv[5])

        temp_folder = Path("./temp_dat")
        if temp_folder.exists():
            shutil.rmtree(temp_folder)
        temp_folder.mkdir(exist_ok=True)

        for rps in range(rps_base, rps_base + (rps_inc * increments), rps_inc):
            print(f"Testing at {rps}")
            result = subprocess.run(["k6", "run", "-e", f"TARGET_URL={hostname}", "-e", f"TARGET_RPS={rps}", "-e", f"SAVE_LOC={temp_folder / f"rps_{rps}.json"}", "ramping_load_test.js"])
            print("Finished.")