; Function definitions
(function_definition
  name: (identifier) @name) @definition.function

; Class definitions
(class_definition
  name: (identifier) @name) @definition.class

; Method definitions
(function_definition
  name: (identifier) @name
  parameters: (parameters
    (identifier) @parameter)) @definition.method

; Variable assignments
(assignment
  left: (identifier) @name) @definition.variable

; Function parameters
(parameters (identifier) @parameter)

; Imports
(import_statement name: (dotted_name) @name) @import
(import_from_statement name: (dotted_name) @name) @import

; Function calls
(call
  function: (identifier) @name) @function.call

; Class method calls
(call
  function: (attribute
    attribute: (identifier) @name)) @method.call

; String literals
(string) @string

; Numeric literals
(integer) @number
(float) @number

; Comments
(comment) @comment
