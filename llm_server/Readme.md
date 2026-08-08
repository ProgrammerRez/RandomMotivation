# LLM SERVER

---

1. Runs LLM explicitly under authentication and restrictions
2. Has Strict Safeguards (active functions) 
3. Provides a specific output schema for a response (schema validation)
4. Has different endpoints and requirements. (/local, /online(with api key as env variable))
5. Tracks token usage for online models (logs it in a json file with other metrics.)
