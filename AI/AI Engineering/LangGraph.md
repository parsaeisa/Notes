# LangGraph (Typescript edition)

The whole design philosophy of LangGraph is a **State Machine**. There is a state, which enters from the top of the graph, goes down to nodes and gets updated. The State object is alive throughout the whole process of graph. 

Using **reducers**, The output of each node is merged into the main state.

**History**: Traditional LangChain chains use a linear pipeline where one step's output feeds directly into the next, without shared memory. Because agentic systems require cycles, reflection loops, and checkpointing, LangGraph replaces this pipeline with a shared central State that every node reads from and updates.

## Project structure

The core of the project is a Graph (Workflow, `new StateGraph()`). For building this graph you can use these methods: 
- `addNode`
- `addEdge`
- `addConditionalEdges`

The names are self-explanotory. 

You have two nodes, `START` and `END`, and you have to connect them to other nodes based on your application logic.

Each node is a function which takes the state as input and returns a stateupdate.

## Connecting to LLMs

An example for Anthropic:
```Typescript
const makeModel = (): ChatAnthropic => new ChatAnthropic({ model: process.env.MODEL_NAME});
```

An example of using:
```Typescript
const extractor = makeModel().withStructuredOutput(ingestSchema, { method: "jsonSchema" });
const result = await extractor.invoke([
    new SystemMessage("Extract structured information from the raw customer support email."),
    new HumanMessage(state.rawEmail),
  ]);
```

The Schema is a `z.object`. Seems like it's a special way of objecting. Idk.