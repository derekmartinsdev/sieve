const examples = {
  "simple-select": `events
    from s3
        bucket raw
        region us-east-1
        prefix events
        format delta

    extract
        json select message
            event_id event_id string
            event_date event_date date(YYYY-MM-DD)
            value value decimal(18,2)

    select
        event_id
        event_date
        value`,
  "explode": `orders
    from s3
        bucket raw
        region us-east-1
        prefix orders
        format delta

    extract
        json explode message.items array
            sku sku string
            quantity quantity bigint
            price price decimal(18,2)
            quantity * price total decimal(18,2)`,
  "join": `trade
    from s3
        bucket raw
        region us-east-1
        prefix trade
        format delta

    extract
        json select message
            tradeId trade_id bigint
            party.name party_name string

position
    from s3
        bucket raw
        region us-east-1
        prefix position
        format delta

    extract
        json select message
            tradeId trade_id bigint
            positionDate position_date date(YYYY-MM-DD)

trade_position = trade /\\ position -> trade.trade_id = position.trade_id
    select
        trade.trade_id trade_id
        trade.party_name party_name
        position.position_date position_date

    to s3
        bucket processed
        region us-east-1
        prefix trade_position
        format delta
        mode overwrite`,
  "transform-pipes": `payments
    from s3
        bucket finance
        region us-east-1
        prefix payments
        format delta

    extract
        json select message
            raw_amount raw_amount string

    transform
        clean_amount = raw_amount
        | cast decimal(18,2)
        | default(0) decimal(18,2)
        | cast string
        | replace(".", ",")
        | prefix("R$")
        | hash()

    select
        clean_amount string`,
  "semantic-error": `sales_missing
    from s3
        bucket prd_tables
        region us-east-1
        prefix trade
        format parquet

    extract
        json explode message.perAcquisition array
            quantity quantity string
            quantity * missing_price total decimal(18,2)`
};

const sourceEditor = document.getElementById("sourceEditor");
const output = document.getElementById("output");
const diagnostic = document.getElementById("diagnostic");
const runButton = document.getElementById("runButton");
const runLabel = document.getElementById("runLabel");
const exampleSelect = document.getElementById("exampleSelect");
const resetButton = document.getElementById("resetButton");
const copyButton = document.getElementById("copyButton");
const downloadButton = document.getElementById("downloadButton");

let wasmReady = false;
let generatedOutput = "";

function loadExample(name, updateHash = false) {
  sourceEditor.value = examples[name] || examples["simple-select"];
  exampleSelect.value = name in examples ? name : "simple-select";
  if (updateHash) history.replaceState(null, "", `#${exampleSelect.value}`);
  clearOutput();
  if (exampleSelect.value === "semantic-error" && wasmReady) {
    setTimeout(runTranspiler, 0);
  }
}

function clearOutput() {
  generatedOutput = "";
  output.innerHTML = '<code class="muted">Generated PySpark will appear here.</code>';
  diagnostic.classList.add("hidden");
  diagnostic.textContent = "";
}

function runTranspiler() {
  if (!wasmReady || typeof sieveTranspile !== "function") return;

  const result = JSON.parse(sieveTranspile(sourceEditor.value));
  if (result.success) {
    generatedOutput = result.output;
    output.textContent = result.output;
    diagnostic.classList.add("hidden");
  } else {
    generatedOutput = "";
    output.innerHTML = '<code class="muted">Compilation failed.</code>';
    diagnostic.textContent = result.error || "Unknown transpiler error";
    diagnostic.classList.remove("hidden");
  }
}

async function loadWasm() {
  if (!window.Go || !WebAssembly.instantiateStreaming) {
    runLabel.textContent = "WASM unavailable";
    return;
  }

  try {
    const go = new Go();
    const result = await WebAssembly.instantiateStreaming(fetch("./sieve.wasm"), go.importObject);
    go.run(result.instance);
    wasmReady = true;
    runButton.disabled = false;
    runLabel.textContent = "Compile";
    if (exampleSelect.value === "semantic-error") {
      setTimeout(runTranspiler, 0);
    }
  } catch (error) {
    runLabel.textContent = "WASM unavailable";
    diagnostic.textContent = `Could not load the transpiler: ${error.message}`;
    diagnostic.classList.remove("hidden");
  }
}

const hashExample = location.hash.slice(1);
loadExample(examples[hashExample] ? hashExample : "simple-select");

exampleSelect.addEventListener("change", () => loadExample(exampleSelect.value, true));
resetButton.addEventListener("click", () => loadExample(exampleSelect.value));
runButton.addEventListener("click", runTranspiler);

copyButton.addEventListener("click", async () => {
  if (!generatedOutput) return;
  await navigator.clipboard.writeText(generatedOutput);
  copyButton.querySelector(".material-symbols-outlined").textContent = "check";
  setTimeout(() => {
    copyButton.querySelector(".material-symbols-outlined").textContent = "content_copy";
  }, 1200);
});

downloadButton.addEventListener("click", () => {
  if (!generatedOutput) return;
  const blob = new Blob([generatedOutput], { type: "text/x-python" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = "pipeline.py";
  link.click();
  URL.revokeObjectURL(url);
});

sourceEditor.addEventListener("keydown", event => {
  if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
    event.preventDefault();
    runTranspiler();
  }
});

loadWasm();
