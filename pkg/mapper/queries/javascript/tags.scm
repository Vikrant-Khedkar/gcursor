; Function declaration
(function_declaration
  name: (identifier) @name) @definition.function

; Class declaration
(class_declaration
  name: (identifier) @name) @definition.class

; Class method
(method_definition
  name: (property_identifier) @name) @definition.method

; Variable declaration
(variable_declarator
  name: (identifier) @name) @definition.variable
