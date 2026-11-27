// Code generated from the provider packages; DO NOT EDIT.
import { Expr } from "../../../ts/types";
import { packageSchema, provider } from "../../../ts/typed";

export namespace naming {
  /** #Name is a resource's name: its team, then its application. */
  export const Name = provider<{ team: Expr<string>; app: Expr<string> }, { name: Expr<string> }>("acme-web/v1/naming", "naming.#Name");
}
