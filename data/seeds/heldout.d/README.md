One file per branch or experiment: `<branch>.json`, an object of top-level register keys (for example `my_experiment_recert`,
`results`). data/seeds/check.py merges them with ../heldout.json (which keeps every older key) and fails a key defined twice;
Go readers use scenario.ReadRegister. Never edit another branch's file; new registrations never touch heldout.json.
