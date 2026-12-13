# Session engine

Session serializes mutations with a mutex. Start requires a participant. Tick advances one expired phase; a future transport scheduler must call it. Manual and unlimited phases require Skip. Hybrid waits after results. Timed answers include 300 ms grace. Tokens are private; views omit correct answers and scores until results. Default operational participant cap is 1000. Analytics and host roster are future work.
